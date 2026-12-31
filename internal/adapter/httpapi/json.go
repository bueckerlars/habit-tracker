package httpapi

import (
	"habit-tracker/internal/app"
	"habit-tracker/internal/domain"
	"habit-tracker/internal/domain/streak"
)

// The JSON format of the API; mirrored in web/src/lib/types.ts.

type userJSON struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Description string `json:"description"`
	Avatar      string `json:"avatar"` // address of the picture or empty
	IsAdmin     bool   `json:"is_admin"`
	Welcomed    bool   `json:"welcomed"` // finished or skipped the guided start
	NudgesOff   bool   `json:"nudges_off"`
	EndedDay    string `json:"ended_day"` // the last one they ended before 4:00, or empty
}

type inviteJSON struct {
	ID        int64 `json:"id"`
	ExpiresAt int64 `json:"expires_at"`
}

type passkeyJSON struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
}

type apiTokenJSON struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CanLog    bool   `json:"can_log"` // otherwise it only reads
	CreatedAt int64  `json:"created_at"`
	LastUsed  int64  `json:"last_used"` // 0 = never
}

type ruleJSON struct {
	Kind     string `json:"kind"`
	Weekdays int    `json:"weekdays"`
	Times    int    `json:"times"`
	Target   int    `json:"target"`
}

type detailsJSON struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Emoji       string   `json:"emoji"`
	Color       string   `json:"color"`
	Unit        string   `json:"unit"`
	Step        int      `json:"step"`
	Amounts     []int    `json:"amounts"`
	Rule        ruleJSON `json:"rule"`
}

// placeJSON is how I sort a habit into my own list.
type placeJSON struct {
	TimeOfDay string `json:"time_of_day"` // morning, midday, evening or empty
	Category  string `json:"category"`
}

// valuesJSON is what a member of a group can change for themselves.
type valuesJSON struct {
	Target  int   `json:"target"`
	Step    int   `json:"step"`
	Amounts []int `json:"amounts"`
}

// habitJSON has the values that apply to me, or to the participant whose progress it is, in detailsJSON.
type habitJSON struct {
	ID        string `json:"id"`
	GroupID   *int64 `json:"group_id"` // null = personal
	GroupName string `json:"group_name"`
	detailsJSON
	Archived bool   `json:"archived"`
	CanEdit  bool   `json:"can_edit"`
	Joined   bool   `json:"joined"`
	Reminder string `json:"reminder"` // my own, HH:MM or empty
	placeJSON
	Defaults valuesJSON `json:"defaults"` // for everyone without own ones
	Own      valuesJSON `json:"own"`      // target or step 0 = the defaults; amounts of others are left out
	SomeOwn  bool       `json:"some_own"` // someone has own ones; only for who can edit a group habit
}

type dayJSON struct {
	Count int `json:"count"`
	Level int `json:"level"`
}

// rangeJSON includes both days.
type rangeJSON struct {
	From  string `json:"from"`
	Until string `json:"until"` // empty = open-ended
}

type breakJSON struct {
	ID      int64  `json:"id"`
	HabitID string `json:"habit_id"` // empty = all habits
	rangeJSON
}

type milestoneJSON struct {
	Count int    `json:"count"`
	Day   string `json:"day"` // on which a streak was that long for the first time
}

type progressJSON struct {
	habitJSON
	Current   int                `json:"current"`
	Longest   int                `json:"longest"`
	Total     int                `json:"total"`
	Rate      int                `json:"rate"` // -1 if nothing was expected
	Due       bool               `json:"due"`
	Paused    bool               `json:"paused"` // on a break today
	Breaks    []rangeJSON        `json:"breaks"` // up to today
	WeekDone  int                `json:"week_done"`
	DoneToday bool               `json:"done_today"`
	Days      map[string]dayJSON `json:"days"`
	FirstDay  string             `json:"first_day"`
	Since     string             `json:"since,omitempty"` // first day that can be clean, only for a habit to quit
	Shares    []int64            `json:"shares"`
	Photo     string             `json:"photo"`              // of today's entry, address or empty
	Notes     map[string]string  `json:"notes,omitempty"`    // text per day, only for their author and with the full history
	Weekdays  []shareJSON        `json:"weekdays,omitempty"` // Monday first, like the notes; only with at least 4 weeks

	Milestones     []milestoneJSON `json:"milestones"` // in the unit of the streaks
	NextMilestones []int           `json:"next_milestones"`
	MilestoneToday int             `json:"milestone_today"` // reached by the current streak today, or 0
}

type shareJSON struct {
	Done int `json:"done"` // relapses of a habit to quit
	Of   int `json:"of"`
}

// statsJSON covers all habits except those to quit.
type statsJSON struct {
	Days     map[string]shareJSON `json:"days"`               // without those on which nothing counted
	Weekdays []shareJSON          `json:"weekdays,omitempty"` // Monday first, only for the rolling year and with at least 4 weeks
	FirstDay string               `json:"first_day"`          // empty without habits
}

// reviewJSON looks back on one calendar year.
type reviewJSON struct {
	FirstYear   int                  `json:"first_year"` // with anything to look back on
	ActiveDays  int                  `json:"active_days"`
	Done        int                  `json:"done"`
	Streak      *reviewStreakJSON    `json:"streak"`
	Regular     *reviewRateJSON      `json:"regular"`
	BestWeekday int                  `json:"best_weekday"` // 0 = Monday, -1 = none
	BestMonth   int                  `json:"best_month"`   // 0 = January, -1 = none
	Clean       []reviewCleanJSON    `json:"clean"`        // habits to quit
	Days        map[string]shareJSON `json:"days"`
}

type reviewStreakJSON struct {
	Name   string `json:"name"`
	Emoji  string `json:"emoji"`
	Length int    `json:"length"`
	Weekly bool   `json:"weekly"` // counted in weeks
}

type reviewRateJSON struct {
	Name  string `json:"name"`
	Emoji string `json:"emoji"`
	Rate  int    `json:"rate"` // percent
}

type reviewCleanJSON struct {
	Name  string `json:"name"`
	Emoji string `json:"emoji"`
	Days  int    `json:"days"`
}

type groupJSON struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	OwnerID     int64  `json:"owner_id"`
	MemberCount int    `json:"member_count"`
}

type memberJSON struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Description string `json:"description,omitempty"`
	Avatar      string `json:"avatar,omitempty"`
}

type reactionJSON struct {
	User  memberJSON `json:"user"`
	Emoji string     `json:"emoji"`
}

type commentJSON struct {
	ID        int64        `json:"id"`
	User      memberJSON   `json:"user"`
	ParentID  int64        `json:"parent_id"` // 0 for the first of a thread
	ReplyTo   string       `json:"reply_to"`  // username or empty
	Likes     []memberJSON `json:"likes"`
	Text      string       `json:"text"`
	CreatedAt int64        `json:"created_at"`
}

type entryJSON struct {
	Count     int            `json:"count"`
	Photo     string         `json:"photo"` // address or empty
	Reactions []reactionJSON `json:"reactions"`
	Comments  []commentJSON  `json:"comments"`
}

type feedItemJSON struct {
	entryJSON
	PhotoID int64         `json:"photo_id"`
	Day     string        `json:"day"`
	User    memberJSON    `json:"user"`
	Habit   feedHabitJSON `json:"habit"`
	Relapse bool          `json:"relapse"` // of a habit to quit
}

type feedHabitJSON struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Emoji    string `json:"emoji"`
	Color    string `json:"color"`
	Archived bool   `json:"archived"`
	GroupID  *int64 `json:"group_id"` // see app.FeedItem; always null in the news
}

type feedJSON struct {
	Items []feedItemJSON `json:"items"`
	More  bool           `json:"more"`
}

// newsJSON has neither habit, owner nor text for a nudge.
type newsJSON struct {
	Kind      domain.NewsKind `json:"kind"`
	User      memberJSON      `json:"user"`
	Habit     feedHabitJSON   `json:"habit"`
	Day       string          `json:"day"`
	Owner     memberJSON      `json:"owner"` // whose entry it is
	Text      string          `json:"text"`  // the emoji or the comment
	CreatedAt int64           `json:"created_at"`
	Unseen    bool            `json:"unseen"`
}

type memberProgressJSON struct {
	User      memberJSON     `json:"user"`
	Habit     progressJSON   `json:"habit"`
	Reactions []reactionJSON `json:"reactions"` // to today's entry
	Comments  int            `json:"comments"`  // on today's entry
	CanNudge  bool           `json:"can_nudge"` // something is open today and they accept nudges
	Nudged    bool           `json:"nudged"`    // by the reader today; only set with can_nudge
}

type groupHabitJSON struct {
	habitJSON
	Participants []memberProgressJSON `json:"participants"`
	Previous     []previousJSON       `json:"previous"`
}

type previousJSON struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Emoji   string `json:"emoji"`
	Days    int    `json:"days"`
	Differs bool   `json:"differs"`
}

type challengeJSON struct {
	ID      int64                `json:"id"`
	HabitID string               `json:"habit_id"`
	Kind    domain.ChallengeKind `json:"kind"`
	Name    string               `json:"name"` // empty = that of the habit
	rangeJSON
	Target int `json:"target"` // together: sum of all counts, everyone: days per person
}

type challengeProgressJSON struct {
	challengeJSON
	Sum          int                   `json:"sum"` // like the next two only with the kind together
	Own          int                   `json:"own"`
	Contributors int                   `json:"contributors"`
	People       []challengePersonJSON `json:"people"` // only with the kind everyone, once it has started
}

type challengePersonJSON struct {
	User memberJSON `json:"user"`
	Days int        `json:"days"`
}

type groupDetailJSON struct {
	ID         int64                   `json:"id"`
	Name       string                  `json:"name"`
	OwnerID    int64                   `json:"owner_id"`
	Members    []memberJSON            `json:"members"`
	Habits     []groupHabitJSON        `json:"habits"`
	Shared     []memberProgressJSON    `json:"shared"`
	Challenges []challengeProgressJSON `json:"challenges"` // running, upcoming, then the latest that have ended
	JoinToken  string                  `json:"join_token,omitempty"`
}

// mapAll never returns nil, so JSON always gets an array.
func mapAll[In, Out any](in []In, convert func(In) Out) []Out {
	out := make([]Out, len(in))
	for i, v := range in {
		out[i] = convert(v)
	}
	return out
}

func toUser(u domain.User) userJSON {
	return userJSON{u.ID, u.Username, u.Description, avatarURL(u.ID, u.Avatar), u.IsAdmin, u.Welcomed, u.NudgesOff, u.EndedDay}
}

func toInvite(i domain.Invite) inviteJSON { return inviteJSON(i) }

func toPasskey(p domain.Passkey) passkeyJSON { return passkeyJSON{p.ID, p.Name, p.CreatedAt} }

func (d detailsJSON) details() domain.Details {
	return domain.Details{
		Name: d.Name, Description: d.Description, Emoji: d.Emoji, Color: d.Color, Unit: d.Unit, Step: d.Step, Amounts: d.Amounts,
		Rule: streak.Rule{Kind: d.Rule.Kind, Weekdays: d.Rule.Weekdays, Times: d.Rule.Times, Target: d.Rule.Target},
	}
}

func toHabit(v app.HabitView) habitJSON {
	d := v.Personal()
	out := habitJSON{
		ID: v.ID, Archived: v.Archived, CanEdit: v.CanEdit, Joined: v.Joined, Reminder: v.Reminder, placeJSON: placeJSON(v.Place),
		detailsJSON: detailsJSON{
			v.Name, v.Description, v.Emoji, v.Color, v.Unit, d.Step, append([]int{}, d.Amounts...),
			ruleJSON{v.Rule.Kind, v.Rule.Weekdays, v.Rule.Times, d.Rule.Target},
		},
		Defaults: valuesJSON{v.Rule.Target, v.Step, append([]int{}, v.Amounts...)},
		Own:      valuesJSON{streak.CurrentTarget(v.Own.Targets), v.Own.Step, append([]int{}, v.Own.Amounts...)},
		SomeOwn:  v.SomeOwn,
	}
	if v.Group != nil {
		out.GroupID, out.GroupName = &v.Group.ID, v.Group.Name
	}
	return out
}

func toRange(p streak.Pause) rangeJSON {
	if p.End == "" {
		return rangeJSON{From: p.Start}
	}
	return rangeJSON{p.Start, streak.AddDays(p.End, -1)}
}

func toBreak(b domain.Break) breakJSON { return breakJSON{b.ID, b.HabitID, toRange(b.Pause)} }

func toReview(r app.Review) reviewJSON {
	out := reviewJSON{
		FirstYear: r.FirstYear, ActiveDays: r.ActiveDays, Done: r.Done,
		BestWeekday: r.BestWeekday, BestMonth: r.BestMonth, Days: toDayShares(r.Days),
		Clean: mapAll(r.Clean, func(c app.ReviewClean) reviewCleanJSON {
			return reviewCleanJSON{c.Habit.Name, c.Habit.Emoji, c.Days}
		}),
	}
	if s := r.Streak; s != nil {
		out.Streak = &reviewStreakJSON{s.Habit.Name, s.Habit.Emoji, s.Length, s.Weekly}
	}
	if b := r.Regular; b != nil {
		out.Regular = &reviewRateJSON{b.Habit.Name, b.Habit.Emoji, b.Rate}
	}
	return out
}

func toProgress(p app.Progress) progressJSON {
	days := make(map[string]dayJSON, len(p.Days))
	for d, v := range p.Days {
		days[d] = dayJSON(v)
	}
	return progressJSON{
		habitJSON: toHabit(p.HabitView),
		Current:   p.Current, Longest: p.Longest, Total: p.Total, Rate: p.Rate,
		Due: p.Due, Paused: p.Paused, Breaks: mapAll(p.Breaks, toRange), WeekDone: p.WeekDone, DoneToday: p.DoneToday,
		Days: days, FirstDay: p.FirstDay, Since: p.Since,
		Shares: append([]int64{}, p.Shares...),
		Photo:  photoURL(p.Photo, p.ID),
		Notes:  p.Notes, Weekdays: toShares(p.Weekdays),

		Milestones:     mapAll(p.Milestones, func(m streak.Milestone) milestoneJSON { return milestoneJSON(m) }),
		NextMilestones: p.NextMilestones, MilestoneToday: p.MilestoneToday,
	}
}

func toShares(s []streak.Share) []shareJSON {
	return mapAll(s, func(v streak.Share) shareJSON { return shareJSON(v) })
}

func toDayShares(s map[string]streak.Share) map[string]shareJSON {
	days := make(map[string]shareJSON, len(s))
	for d, v := range s {
		days[d] = shareJSON(v)
	}
	return days
}

func toGroup(g domain.Group) groupJSON { return groupJSON{g.ID, g.Name, g.OwnerID, g.MemberCount} }

func toMember(m domain.Member) memberJSON {
	return memberJSON{m.ID, m.Username, m.Description, avatarURL(m.ID, m.Avatar)}
}

func toReaction(r domain.Reaction) reactionJSON { return reactionJSON{toMember(r.User), r.Emoji} }

func toComment(c domain.Comment) commentJSON {
	return commentJSON{c.ID, toMember(c.User), c.ParentID, c.ReplyTo.Username, mapAll(c.Likes, toMember), c.Text, c.CreatedAt.Unix()}
}

func toEntry(e app.Entry, habitID string) entryJSON {
	return entryJSON{e.Count, photoURL(e.Photo, habitID), mapAll(e.Reactions, toReaction), mapAll(e.Comments, toComment)}
}

func toFeedItem(i app.FeedItem) feedItemJSON {
	return feedItemJSON{
		toEntry(i.Entry, i.Habit.ID), i.Photo.ID, i.Photo.Entry.Day, toMember(i.User),
		feedHabitJSON{i.Habit.ID, i.Habit.Name, i.Habit.Emoji, i.Habit.Color, i.Habit.Archived, i.GroupID},
		i.Habit.Rule.Quit(),
	}
}

func toNews(n app.News) newsJSON {
	return newsJSON{n.Kind, toMember(n.User), feedHabitJSON{n.HabitID, n.HabitName, n.HabitEmoji, n.HabitColor, n.HabitArchived, nil}, n.Day, toMember(n.Owner), n.Text, n.CreatedAt.Unix(), n.Unseen}
}

func toMemberProgress(mp app.MemberProgress) memberProgressJSON {
	return memberProgressJSON{toMember(mp.User), toProgress(mp.Habit), mapAll(mp.Reactions, toReaction), mp.Comments, mp.CanNudge, mp.Nudged}
}

func toGroupHabit(h app.GroupHabit) groupHabitJSON {
	return groupHabitJSON{toHabit(h.HabitView), mapAll(h.Participants, toMemberProgress), mapAll(h.Previous, func(p app.PreviousHabit) previousJSON {
		return previousJSON{p.ID, p.Name, p.Emoji, p.Days, p.Differs}
	})}
}

func (c challengeJSON) challenge(id int64) domain.Challenge {
	return domain.Challenge{ID: id, HabitID: c.HabitID, Kind: c.Kind, Name: c.Name, From: c.From, Until: c.Until, Target: c.Target}
}

func toChallenge(c app.ChallengeProgress) challengeProgressJSON {
	return challengeProgressJSON{
		challengeJSON{c.ID, c.HabitID, c.Kind, c.Name, rangeJSON{c.From, c.Until}, c.Target},
		c.Sum, c.Own, c.Contributors,
		mapAll(c.People, func(p app.ChallengePerson) challengePersonJSON { return challengePersonJSON{toMember(p.User), p.Days} }),
	}
}

func toGroupDetail(d app.GroupDetail) groupDetailJSON {
	return groupDetailJSON{
		ID: d.ID, Name: d.Name, OwnerID: d.OwnerID, JoinToken: d.JoinToken,
		Members:    mapAll(d.Members, toMember),
		Habits:     mapAll(d.Habits, toGroupHabit),
		Shared:     mapAll(d.Shared, toMemberProgress),
		Challenges: mapAll(d.Challenges, toChallenge),
	}
}
