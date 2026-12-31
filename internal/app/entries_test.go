package app_test

import (
	"bytes"
	"image"
	"image/jpeg"
	"slices"
	"strings"
	"testing"
	"time"

	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
)

func reactions(t *testing.T, core *app.App, actor app.Actor, e domain.EntryID) int {
	t.Helper()
	entry, err := core.Entry(t.Context(), actor, e)
	expect(t, err, nil)
	return len(entry.Reactions)
}

func TestOnlyThoseWhoSeeAnEntryCanReact(t *testing.T) {
	core, owner, member, outsider, group := newGroup(t)
	h := create(t, core, member, "Read").ID
	log(t, core, member, h, member.Today)
	e := domain.EntryID{HabitID: h, UserID: member.UserID, Day: member.Today}
	react := func(actor app.Actor, on bool) error { return core.React(t.Context(), actor, e, "🔥", on) }

	expect(t, react(owner, true), domain.ErrNotFound) // still private
	expect(t, react(member, true), nil)
	expect(t, core.ShareHabit(t.Context(), member, h, []int64{group}), nil)
	expect(t, react(owner, true), nil)
	expect(t, react(owner, true), nil) // twice counts once
	expect(t, react(outsider, true), domain.ErrNotFound)
	_, err := core.Entry(t.Context(), outsider, e)
	expect(t, err, domain.ErrNotFound)
	if n := reactions(t, core, owner, e); n != 2 {
		t.Errorf("%d reactions", n)
	}
	if s := detail(t, core, owner, group).Shared; len(s) != 1 || len(s[0].Reactions) != 2 {
		t.Errorf("shared %+v", s)
	}
	expect(t, core.React(t.Context(), owner, e, "💩", true), domain.ErrInvalid)
	empty := e
	empty.Day = "2026-12-29"
	expect(t, core.React(t.Context(), owner, empty, "🔥", true), domain.ErrNotFound)
	stranger := e
	stranger.UserID = outsider.UserID // does not track this habit
	expect(t, core.React(t.Context(), owner, stranger, "🔥", true), domain.ErrNotFound)

	expect(t, react(owner, false), nil)
	expect(t, core.ArchiveHabit(t.Context(), member, h), nil)
	expect(t, react(owner, true), domain.ErrNotFound)
	expect(t, react(member, true), domain.ErrForbidden)
	expect(t, react(member, false), nil)
}

func TestReactionsStayWithTheEntry(t *testing.T) {
	core, owner, member, outsider, group := newGroup(t)
	g, err := core.CreateGroupHabit(t.Context(), owner, group, daily(8))
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), member, g.ID, 0, ""), nil)
	log(t, core, member, g.ID, member.Today)
	e := domain.EntryID{HabitID: g.ID, UserID: member.UserID, Day: member.Today}
	expect(t, core.React(t.Context(), owner, e, "👏", true), nil)
	expect(t, core.React(t.Context(), outsider, e, "👏", true), domain.ErrNotFound)

	set := func(count int, discard bool) error {
		_, err := core.SetDay(t.Context(), member, g.ID, member.Today, count, discard)
		return err
	}
	expect(t, set(2, false), nil)
	if reactions(t, core, member, e) != 1 {
		t.Error("changing the count lost the reaction")
	}
	expect(t, set(0, false), domain.ErrEntryInUse)

	expect(t, core.LeaveHabit(t.Context(), member, g.ID), nil)
	e.HabitID = archived(t, core, member)[0].ID
	if reactions(t, core, member, e) != 1 {
		t.Error("the reaction did not move to the personal copy")
	}

	expect(t, core.RestoreHabit(t.Context(), member, e.HabitID), nil)
	_, err = core.SetDay(t.Context(), member, e.HabitID, e.Day, 0, true)
	expect(t, err, nil)
	log(t, core, member, e.HabitID, e.Day)
	if reactions(t, core, member, e) != 0 {
		t.Error("the reaction survived its entry")
	}
}

func TestComments(t *testing.T) {
	core, owner, member, outsider, group := newGroup(t)
	g, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	expect(t, core.JoinHabit(t.Context(), member, g.ID, 0, ""), nil)
	log(t, core, member, g.ID, member.Today)
	log(t, core, owner, g.ID, owner.Today)
	e := domain.EntryID{HabitID: g.ID, UserID: member.UserID, Day: member.Today}
	comment := func(actor app.Actor, text string) error { return core.Comment(t.Context(), actor, e, text, 0) }
	comments := func(actor app.Actor) []domain.Comment {
		t.Helper()
		entry, err := core.Entry(t.Context(), actor, e)
		expect(t, err, nil)
		return entry.Comments
	}

	expect(t, comment(owner, " Nice! "), nil)
	expect(t, comment(member, strings.Repeat("ü", 500)), nil)
	expect(t, comment(owner, strings.Repeat("ü", 501)), domain.ErrInvalid)
	expect(t, comment(owner, " \n"), domain.ErrInvalid)
	expect(t, comment(outsider, "Hi"), domain.ErrNotFound)
	all := comments(owner)
	if len(all) != 2 || all[0].Text != "Nice!" || all[0].User.Username != "owner" || all[0].CreatedAt.IsZero() {
		t.Fatalf("comments %+v", all)
	}
	if n := detail(t, core, owner, group).Habits[0].Participants[1].Comments; n != 2 {
		t.Errorf("group page counts %d comments", n)
	}

	remove := func(actor app.Actor, e domain.EntryID, id int64) error {
		return core.DeleteComment(t.Context(), actor, e, id)
	}
	other := e
	other.UserID = owner.UserID
	expect(t, remove(owner, other, all[1].ID), domain.ErrNotFound) // owning one entry gives no power over another
	expect(t, remove(outsider, e, all[0].ID), domain.ErrNotFound)
	expect(t, remove(owner, e, all[1].ID), domain.ErrForbidden) // not even as the group's owner
	expect(t, remove(member, e, all[1].ID), nil)

	_, err = core.SetDay(t.Context(), member, g.ID, e.Day, 0, false)
	expect(t, err, domain.ErrEntryInUse)
	expect(t, core.ArchiveHabit(t.Context(), owner, g.ID), nil)
	expect(t, comment(owner, "Late"), domain.ErrForbidden)
	expect(t, core.RestoreHabit(t.Context(), owner, g.ID), nil)

	expect(t, core.LeaveHabit(t.Context(), member, g.ID), nil)
	e.HabitID = archived(t, core, member)[0].ID
	if len(comments(member)) != 1 {
		t.Error("the comment did not move to the personal copy")
	}
	expect(t, remove(member, e, all[0].ID), nil) // someone else's, on an archived entry
	if len(comments(member)) != 0 {
		t.Error("the comment is still there")
	}
}

func TestCommentsAcrossGroupsHideThePicture(t *testing.T) {
	core, owner, member, outsider, first := newGroup(t)
	g, err := core.CreateGroup(t.Context(), member, "Second")
	expect(t, err, nil)
	_, err = core.JoinGroup(t.Context(), outsider, g.JoinToken)
	expect(t, err, nil)
	var picture bytes.Buffer
	expect(t, jpeg.Encode(&picture, image.NewGray(image.Rect(0, 0, 8, 8)), nil), nil)
	_, err = core.SetAvatar(t.Context(), outsider, picture.Bytes())
	expect(t, err, nil)

	h := create(t, core, member, "Read").ID
	log(t, core, member, h, member.Today)
	expect(t, core.ShareHabit(t.Context(), member, h, []int64{first, g.ID}), nil)
	e := domain.EntryID{HabitID: h, UserID: member.UserID, Day: member.Today}
	expect(t, core.Comment(t.Context(), outsider, e, "Hi", 0), nil)
	for actor, visible := range map[app.Actor]bool{owner: false, member: true, outsider: true} {
		entry, err := core.Entry(t.Context(), actor, e)
		expect(t, err, nil)
		if len(entry.Comments) != 1 || (entry.Comments[0].User.Avatar != "") != visible {
			t.Errorf("user %d sees %+v", actor.UserID, entry.Comments)
		}
	}
}

func TestPhotos(t *testing.T) {
	core, owner, member, _, group := newGroup(t)
	encode := func(side int) []byte {
		var b bytes.Buffer
		expect(t, jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, side, 8)), nil), nil)
		return b.Bytes()
	}
	h := create(t, core, member, "Read").ID
	e := domain.EntryID{HabitID: h, UserID: member.UserID, Day: member.Today}
	set := func(actor app.Actor, image []byte) error { return core.SetPhoto(t.Context(), actor, e, image, true) }
	see := func(actor app.Actor) error {
		_, err := core.Photo(t.Context(), actor, e)
		return err
	}

	expect(t, set(member, encode(8)), domain.ErrNotFound) // a photo alone does not log the day
	log(t, core, member, h, member.Today)
	expect(t, set(member, encode(1601)), domain.ErrInvalidImage)
	expect(t, set(member, append(encode(8), make([]byte, 1<<20)...)), domain.ErrInvalidImage)
	expect(t, set(member, encode(1600)), nil)
	before, err := core.Entry(t.Context(), member, e)
	expect(t, err, nil)
	expect(t, set(member, encode(8)), nil)
	after, err := core.Entry(t.Context(), member, e)
	expect(t, err, nil)
	if before.Photo.Version == "" || after.Photo.Version == before.Photo.Version {
		t.Errorf("versions %q and %q", before.Photo.Version, after.Photo.Version)
	}

	expect(t, see(owner), domain.ErrNotFound)
	expect(t, core.ShareHabit(t.Context(), member, h, []int64{group}), nil)
	expect(t, see(owner), nil)
	expect(t, set(owner, encode(8)), domain.ErrForbidden)
	expect(t, core.RemovePhoto(t.Context(), owner, e), domain.ErrForbidden)
	if s := detail(t, core, owner, group).Shared; s[0].Habit.Photo.Version != after.Photo.Version {
		t.Error("the group page does not show the photo")
	}

	_, err = core.SetDay(t.Context(), member, h, e.Day, 0, false)
	expect(t, err, domain.ErrEntryInUse)
	_, err = core.SetDay(t.Context(), member, h, e.Day, 5, false)
	expect(t, err, nil)
	expect(t, see(member), nil)
	expect(t, core.ArchiveHabit(t.Context(), member, h), nil)
	expect(t, set(member, encode(8)), domain.ErrForbidden)
	expect(t, core.RemovePhoto(t.Context(), member, e), nil)
	expect(t, see(member), domain.ErrNotFound)
}

func TestFeedShowsWhatTheGroupsShow(t *testing.T) {
	core, owner, member, outsider, group := newGroup(t)
	var picture bytes.Buffer
	expect(t, jpeg.Encode(&picture, image.NewGray(image.Rect(0, 0, 8, 8)), nil), nil)
	photo := func(actor app.Actor, habit string, day string) {
		t.Helper()
		log(t, core, actor, habit, day)
		expect(t, core.SetPhoto(t.Context(), actor, domain.EntryID{HabitID: habit, UserID: actor.UserID, Day: day}, picture.Bytes(), true), nil)
	}
	feed := func(actor app.Actor, before int64, want ...string) []app.FeedItem {
		t.Helper()
		items, more, err := core.Feed(t.Context(), actor, before)
		expect(t, err, nil)
		got := []string{}
		for _, i := range items {
			got = append(got, i.Habit.Name+" "+i.Photo.Entry.Day)
		}
		if !slices.Equal(got, want) || more {
			t.Fatalf("feed %v (more: %v), want %v", got, more, want)
		}
		return items
	}

	secret, shared := create(t, core, member, "Secret").ID, create(t, core, member, "Shared").ID
	g, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	photo(member, secret, "2026-12-30")
	photo(member, shared, "2026-12-30")
	photo(owner, g.ID, "2026-12-30")
	photo(member, shared, "2026-12-01") // the latest upload of an older day
	feed(owner, 0, "Run 2026-12-30")
	expect(t, core.ShareHabit(t.Context(), member, shared, []int64{group}), nil)

	all := []string{"Shared 2026-12-01", "Run 2026-12-30", "Shared 2026-12-30"}
	items := feed(owner, 0, all...)
	feed(member, 0, all...) // including their own
	feed(outsider, 0)
	feed(owner, items[0].Photo.ID, all[1:]...)
	photo(member, shared, "2026-12-30") // a replaced photo is new again
	feed(owner, 0, "Shared 2026-12-30", "Shared 2026-12-01", "Run 2026-12-30")

	expect(t, core.ArchiveHabit(t.Context(), member, shared), nil)
	feed(owner, 0, "Run 2026-12-30")
	expect(t, core.RemoveMember(t.Context(), member, group, member.UserID), nil)
	feed(member, 0)
}

func TestNews(t *testing.T) {
	core, now := newApp(t)
	owner := register(t, core, "owner")
	expect(t, core.SetRegistrationMode(t.Context(), owner, domain.RegistrationOpen), nil)
	member := register(t, core, "member")
	g, err := core.CreateGroup(t.Context(), owner, "Runners")
	expect(t, err, nil)
	_, err = core.JoinGroup(t.Context(), member, g.JoinToken)
	expect(t, err, nil)
	h := create(t, core, member, "Read").ID
	log(t, core, member, h, member.Today)
	expect(t, core.ShareHabit(t.Context(), member, h, []int64{g.ID}), nil)
	e := domain.EntryID{HabitID: h, UserID: member.UserID, Day: member.Today}
	has := func(actor app.Actor, want bool) {
		t.Helper()
		got, err := core.HasNews(t.Context(), actor)
		expect(t, err, nil)
		if got != want {
			t.Errorf("user %d has news: %v", actor.UserID, got)
		}
	}
	read := func(unseen ...bool) []app.News {
		t.Helper()
		news, err := core.ReadNews(t.Context(), member)
		expect(t, err, nil)
		got := []bool{}
		for _, n := range news {
			got = append(got, n.Unseen)
		}
		if !slices.Equal(got, unseen) {
			t.Fatalf("unseen %v, want %v", got, unseen)
		}
		return news
	}

	expect(t, core.React(t.Context(), member, e, "🔥", true), nil) // my own is no news
	has(member, false)
	read()
	expect(t, core.React(t.Context(), owner, e, "🔥", true), nil)
	has(member, true)
	has(owner, false)
	read(true)
	has(member, false)
	*now = now.Add(time.Millisecond)
	expect(t, core.Comment(t.Context(), owner, e, "Nice", 0), nil)
	has(member, true)
	if news := read(true, false); news[0].Text != "Nice" || news[1].Text != "🔥" || news[0].HabitName != "Read" {
		t.Errorf("news %+v", news)
	}
	expect(t, core.React(t.Context(), owner, e, "🔥", false), nil)
	read(false)
}

func TestPhotosAreOnlyReplacedOnRequest(t *testing.T) {
	core, owner, _, _, _ := newGroup(t)
	var picture bytes.Buffer
	expect(t, jpeg.Encode(&picture, image.NewGray(image.Rect(0, 0, 8, 8)), nil), nil)
	h := create(t, core, owner, "Run").ID
	log(t, core, owner, h, owner.Today)
	e := domain.EntryID{HabitID: h, UserID: owner.UserID, Day: owner.Today}
	expect(t, core.SetPhoto(t.Context(), owner, e, picture.Bytes(), false), nil)
	expect(t, core.SetPhoto(t.Context(), owner, e, picture.Bytes(), false), domain.ErrEntryInUse)
	expect(t, core.SetPhoto(t.Context(), owner, e, picture.Bytes(), true), nil)
}

func TestManyComments(t *testing.T) {
	t.Parallel() // slow with the race detector
	core, owner, member, _, group := newGroup(t)
	h, err := core.CreateGroupHabit(t.Context(), owner, group, daily(1))
	expect(t, err, nil)
	log(t, core, owner, h.ID, owner.Today)
	e := domain.EntryID{HabitID: h.ID, UserID: owner.UserID, Day: owner.Today}
	for range domain.MaxComments {
		expect(t, core.Comment(t.Context(), member, e, "Hi", 0), nil)
	}
	expect(t, core.Comment(t.Context(), member, e, "Hi", 0), domain.ErrTooManyComments)
	for _, want := range []int{200, 20} { // everything unseen, later only a few
		news, err := core.ReadNews(t.Context(), owner)
		expect(t, err, nil)
		if len(news) != want {
			t.Errorf("%d news, want %d", len(news), want)
		}
	}
}

func TestRepliesAndLikes(t *testing.T) {
	core, now := newApp(t)
	owner := register(t, core, "owner")
	expect(t, core.SetRegistrationMode(t.Context(), owner, domain.RegistrationOpen), nil)
	member, third, outsider := register(t, core, "member"), register(t, core, "third"), register(t, core, "outsider")
	g, err := core.CreateGroup(t.Context(), owner, "Runners")
	expect(t, err, nil)
	for _, actor := range []app.Actor{member, third} {
		_, err = core.JoinGroup(t.Context(), actor, g.JoinToken)
		expect(t, err, nil)
	}
	h := create(t, core, owner, "Read").ID
	log(t, core, owner, h, owner.Today)
	log(t, core, owner, h, "2026-12-01")
	expect(t, core.ShareHabit(t.Context(), owner, h, []int64{g.ID}), nil)
	e := domain.EntryID{HabitID: h, UserID: owner.UserID, Day: owner.Today}
	other := e
	other.Day = "2026-12-01"
	comment := func(actor app.Actor, e domain.EntryID, text string, replyTo int64) error {
		*now = now.Add(time.Millisecond)
		return core.Comment(t.Context(), actor, e, text, replyTo)
	}
	like := func(actor app.Actor, e domain.EntryID, id int64, on bool) error {
		*now = now.Add(time.Millisecond)
		return core.LikeComment(t.Context(), actor, e, id, on)
	}
	comments := func() []domain.Comment {
		t.Helper()
		entry, err := core.Entry(t.Context(), owner, e)
		expect(t, err, nil)
		return entry.Comments
	}
	news := func(actor app.Actor, want ...string) {
		t.Helper()
		has, err := core.HasNews(t.Context(), actor)
		expect(t, err, nil)
		all, err := core.ReadNews(t.Context(), actor)
		expect(t, err, nil)
		got := []string{}
		for _, n := range all {
			got = append(got, string(n.Kind)+" "+n.User.Username+" "+n.Text)
		}
		if !slices.Equal(got, want) || has != (len(want) > 0) {
			t.Errorf("news %q (unseen: %v), want %q", got, has, want)
		}
	}

	expect(t, comment(member, e, "First", 0), nil)
	first := comments()[0].ID
	expect(t, comment(third, e, "Second", first), nil)
	second := comments()[1].ID
	expect(t, comment(member, e, "Third", second), nil)
	all := comments()
	if all[1].ParentID != first || all[1].ReplyTo.Username != "member" || all[2].ParentID != first || all[2].ReplyTo.Username != "third" {
		t.Fatalf("threads %+v", all)
	}
	expect(t, comment(member, other, "Elsewhere", first), domain.ErrNotFound) // belongs to another entry
	expect(t, comment(outsider, e, "Hi", first), domain.ErrNotFound)

	expect(t, like(owner, e, first, true), nil)
	expect(t, like(owner, e, first, true), nil) // twice counts once
	expect(t, like(member, e, first, true), nil)
	expect(t, like(owner, other, first, true), domain.ErrNotFound)
	expect(t, like(outsider, e, first, true), domain.ErrNotFound)
	if likes := comments()[0].Likes; len(likes) != 2 || likes[0].Username != "owner" {
		t.Errorf("likes %+v", likes)
	}

	news(owner, "comment member Third", "comment third Second", "comment member First")
	news(third, "reply member Third")
	expect(t, core.RemoveMember(t.Context(), owner, g.ID, member.UserID), nil)
	news(member)                                                                         // the entry is out of sight
	_, err = core.JoinGroup(t.Context(), member, detail(t, core, owner, g.ID).JoinToken) // removing renews it
	expect(t, err, nil)
	news(member, "like owner First", "reply third Second")

	expect(t, like(owner, e, first, false), nil)
	if likes := comments()[0].Likes; len(likes) != 1 {
		t.Errorf("likes %+v", likes)
	}
	expect(t, core.ArchiveHabit(t.Context(), owner, h), nil)
	expect(t, like(owner, e, first, true), domain.ErrForbidden)
	expect(t, core.DeleteComment(t.Context(), owner, e, first), nil)
	if left := comments(); len(left) != 0 {
		t.Errorf("replies without their comment: %+v", left)
	}
}
