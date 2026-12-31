package httpapi

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// request is one API request with the user who sent it.
type request struct {
	*Server
	w       http.ResponseWriter
	r       *http.Request
	user    domain.User // empty without a valid session
	session app.Session
	actor   app.Actor
}

// handler returns the value to send as JSON.
type handler func(c *request) (any, error)

var statusByKind = map[domain.Kind]int{
	domain.KindInvalid:         http.StatusBadRequest,
	domain.KindUnauthenticated: http.StatusUnauthorized,
	domain.KindForbidden:       http.StatusForbidden,
	domain.KindNotFound:        http.StatusNotFound,
	domain.KindConflict:        http.StatusConflict,
	domain.KindTooManyRequests: http.StatusTooManyRequests,
	domain.KindUnavailable:     http.StatusServiceUnavailable,
}

// maxBody is enough for every request without a photo.
const maxBody = 64 << 10

func (s *Server) serve(h handler, maxBody int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start, status := time.Now(), http.StatusOK
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		result, err := h(&request{Server: s, w: w, r: r})
		var known domain.Error
		switch {
		case errors.As(err, &known):
			status = statusByKind[known.Kind]
			writeJSON(w, r, status, map[string]string{"error": known.Code})
		case errors.Is(err, context.Canceled), err != nil && r.Context().Err() != nil: // the database has its own error for it
			status = 499 // the client is gone; nginx uses this code too
		case err != nil:
			slog.Error("request failed", "route", r.Pattern, "error", err)
			status = http.StatusInternalServerError
			writeJSON(w, r, status, map[string]string{"error": "server_error"})
		default:
			if image, ok := result.(jpegImage); ok {
				w.Header().Set("Content-Type", "image/jpeg")
				w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
				_, _ = w.Write(image) // the client is gone, nobody to tell
				break
			}
			if file, ok := result.(download); ok {
				if err := file.send(w); err != nil {
					if r.Context().Err() == nil {
						slog.Error("download failed", "route", r.Pattern, "error", err)
					}
					panic(http.ErrAbortHandler) // cuts the connection, so that the browser does not take a part for the whole
				}
				break
			}
			writeJSON(w, r, status, result)
		}
		// The route instead of the path, which can contain a join token.
		slog.Debug("request", "route", r.Pattern, "status", status, "duration", time.Since(start))
	}
}

// withSession reads the date and the session of a browser. API tokens count for nothing here.
func withSession(h handler) handler {
	return func(c *request) (any, error) {
		today, err := clientToday(c.r)
		if err != nil {
			return nil, err
		}
		c.actor.Today = today
		if err := c.authenticate(); err != nil {
			return nil, err
		}
		return h(c)
	}
}

// clientToday reads the day that counts on the device. It must be possible somewhere on earth
// right now, where a day can last until 4:00.
func clientToday(r *http.Request) (string, error) {
	now := time.Now().UTC()
	d := r.Header.Get("X-Today")
	if d == "" {
		return streak.Today(now), nil
	}
	if !streak.ValidDay(d) || d < streak.Today(now.Add(-12*time.Hour)) || d > now.Add(14*time.Hour).Format(streak.DayFormat) {
		return "", domain.ErrWrongClock
	}
	return d, nil
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	h.Set("Vary", "Accept-Encoding")
	body, err := json.Marshal(v)
	if err != nil {
		slog.Error("cannot encode the response", "route", r.Pattern, "error", err)
		status, body = http.StatusInternalServerError, []byte(`{"error":"server_error"}`)
	}
	// Small answers fit into one packet anyway. Year grids shrink to about a tenth.
	if len(body) < 1400 || !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.WriteHeader(status)
		_, _ = w.Write(body) // the client is gone, nobody to tell
		return
	}
	h.Set("Content-Encoding", "gzip")
	w.WriteHeader(status)
	z := gzipWriters.Get().(*gzip.Writer)
	defer gzipWriters.Put(z)
	z.Reset(w)
	_, _ = z.Write(body)
	_ = z.Close()
}

var gzipWriters = sync.Pool{New: func() any {
	z, _ := gzip.NewWriterLevel(nil, gzip.BestSpeed) // only fails for an unknown level
	return z
}}

// extendDeadline gives a slow phone 5 more minutes than the server allows for other
// requests. Not every writer supports this.
func (c *request) extendDeadline() {
	control, deadline := http.NewResponseController(c.w), time.Now().Add(5*time.Minute)
	_ = control.SetReadDeadline(deadline)
	_ = control.SetWriteDeadline(deadline)
}

// decode reads the request body as JSON.
func decode[T any](c *request) (in T, err error) {
	if json.NewDecoder(c.r.Body).Decode(&in) != nil {
		err = domain.ErrInvalid
	}
	return
}

func (c *request) pathID(name string) int64 {
	id, _ := strconv.ParseInt(c.r.PathValue(name), 10, 64) // 0 never exists
	return id
}

func (c *request) habitID(name string) string {
	return c.r.PathValue(name)
}
