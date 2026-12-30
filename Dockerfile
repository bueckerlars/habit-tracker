# Both build stages run natively and cross-compile, so multi-platform builds need no emulation.
FROM --platform=$BUILDPLATFORM node:26-alpine AS web
WORKDIR /web
RUN npm install -g pnpm@12
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web/embed.go ./web/
COPY --from=web /web/dist ./web/dist
# The release tag, such as v1.2.3
ARG VERSION=dev
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /habit-tracker ./cmd/habit-tracker && mkdir /data

FROM scratch
COPY --from=server /habit-tracker /habit-tracker
# To look for updates over HTTPS
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=server --chown=1000:1000 /data /data
USER 1000:1000
LABEL org.opencontainers.image.description="Self-hosted habit tracker with GitHub-style year grids"
ENV HABIT_TRACKER_DATABASE_PATH=/data/habits.db
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/habit-tracker"]
