// The JSON the API sends; mirrors internal/adapter/httpapi/json.go.

export interface User {
  id: number
  username: string
  description: string
  /** Address of the picture or empty. */
  avatar: string
  is_admin: boolean
  /** Finished or skipped the guided start. */
  welcomed: boolean
  /** Nobody can nudge me. */
  nudges_off: boolean
  /** The last day I ended before it was over, or empty. See lib/clock.ts. */
  ended_day: string
}
export interface Passkey {
  id: number
  name: string
  created_at: number
}
export interface ApiToken {
  id: number
  name: string
  /** Otherwise it only reads. */
  can_log: boolean
  created_at: number
  /** 0 = never. */
  last_used: number
}
export interface Device {
  id: number
  /** Empty if unknown, like the system. */
  browser: string
  system: string
  last_used: number
  current: boolean
}
export type Registration = 'setup' | 'open' | 'closed' | 'invite'
export interface Rule {
  /** With quit, an entry is a relapse. */
  kind: 'daily' | 'weekdays' | 'weekly' | 'quit'
  weekdays: number
  times: number
  target: number
}

/** How I sort a habit into my own list. */
export interface Place {
  /** Empty = any time. */
  time_of_day: '' | 'morning' | 'midday' | 'evening'
  category: string
}

/** What a member of a group can change for themselves. */
export interface OwnValues {
  target: number
  step: number
  amounts: number[]
}

/** Target, step and amounts are those that apply to me, or to the participant whose progress it is. */
export interface Habit extends Place {
  id: string
  group_id: number | null
  group_name: string
  name: string
  description: string
  emoji: string
  color: string
  /** Of the counts, such as ml, or empty. */
  unit: string
  /** How much one tap adds. With a unit, the first amount to choose. */
  step: number
  /** Further amounts to choose. */
  amounts: number[]
  archived: boolean
  rule: Rule
  can_edit: boolean
  joined: boolean
  /** My own, HH:MM or empty. */
  reminder: string
  /** For everyone without own ones. Like the next two missing in copies from before they existed. */
  defaults?: OwnValues
  /** Target or step 0 = the defaults. Amounts of others are left out. */
  own?: OwnValues
  /** Someone has own ones. Only set for who can edit a group habit. */
  some_own?: boolean
}

/** Both days are included. */
export interface DayRange {
  from: string
  /** Empty = open-ended. */
  until: string
}
export interface Break extends DayRange {
  id: number
  /** Empty = all habits. */
  habit_id: string
}

export type Days = Record<string, { count: number; level: number }>

export interface Progress extends Habit {
  current: number
  longest: number
  total: number
  /** -1 if nothing was expected in the last 30 days. */
  rate: number
  due: boolean
  /** On a break today. */
  paused: boolean
  /** Up to today. */
  breaks: DayRange[]
  week_done: number
  done_today: boolean
  days: Days
  first_day: string
  /** First day that can be clean, only for a habit to quit. */
  since?: string
  shares: number[]
  /** Address of the photo of today's entry or empty. */
  photo: string
  /** Private text per day, only in the full history of my own habit and only if there are any. */
  notes?: Record<string, string>
  /** Last 12 months, Monday first. Only like the notes, and with at least 4 weeks. */
  weekdays?: Share[]
  /** Those the longest streak covers, in its unit, and the day each was first reached. */
  milestones: { count: number; day: string }[]
  /** The first ones after those. */
  next_milestones: number[]
  /** Reached by the current streak today, or 0. */
  milestone_today: number
}

/** How much of what counted was done. Of a habit to quit: relapses on this weekday and in total. */
export interface Share {
  done: number
  of: number
}
/** All my habits together, except those to quit. */
export interface Statistics {
  /** Without those on which nothing counted. */
  days: Record<string, Share>
  /** Monday first, only for the last 12 months and with at least 4 weeks. */
  weekdays?: Share[]
  /** Empty without habits. */
  first_day: string
}

/** Looks back on one calendar year. */
export interface Review {
  /** With anything to look back on. */
  first_year: number
  active_days: number
  /** Over all habits. */
  done: number
  streak: { name: string; emoji: string; length: number; weekly: boolean } | null
  regular: { name: string; emoji: string; rate: number } | null
  /** 0 = Monday, -1 = none. */
  best_weekday: number
  /** 0 = January, -1 = none. */
  best_month: number
  /** Habits to quit. */
  clean: { name: string; emoji: string; days: number }[]
  /** Over all habits, or of those to quit if nothing else was done. */
  days: Statistics['days']
}

export interface Member {
  id: number
  username: string
  description?: string
  avatar?: string
}
export interface Reaction {
  user: Member
  emoji: string
}
export interface Comment {
  id: number
  user: Member
  /** The first comment of the thread, 0 for that one itself. */
  parent_id: number
  /** Username or empty. */
  reply_to: string
  likes: Member[]
  text: string
  created_at: number
}
export interface Entry {
  count: number
  /** Address or empty. */
  photo: string
  reactions: Reaction[]
  comments: Comment[]
}
export interface FeedItem extends Entry {
  photo_id: number
  day: string
  user: Member
  habit: Pick<Habit, 'id' | 'name' | 'emoji' | 'color' | 'archived' | 'group_id'>
  /** Of a habit to quit. */
  relapse: boolean
}
/** A nudge has neither habit, owner nor text. */
export interface News {
  kind: 'reaction' | 'comment' | 'reply' | 'like' | 'nudge'
  user: Member
  habit: FeedItem['habit']
  day: string
  /** Whose entry it is. */
  owner: Member
  /** The emoji or the comment. */
  text: string
  created_at: number
  unseen: boolean
}
export interface MemberProgress {
  user: Member
  habit: Progress
  /** To today's entry. */
  reactions: Reaction[]
  /** On today's entry. */
  comments: number
  /** Something is open today and they accept nudges. */
  can_nudge: boolean
  /** By me today, in any group. Only set with can_nudge. */
  nudged: boolean
}
export interface Group {
  id: number
  name: string
  owner_id: number
  member_count: number
}
/** An own habit whose history can move into a group habit when joining it. */
export interface PreviousHabit {
  id: string
  name: string
  emoji: string
  days: number
  /** The unit is another one, or the group habit had another schedule on some of these days. */
  differs: boolean
}
export type GroupHabit = Habit & { participants: MemberProgress[]; previous: PreviousHabit[] }
/** A shared goal (together) or a challenge (everyone) about a group habit. */
export interface Challenge extends DayRange {
  id: number
  habit_id: string
  kind: 'together' | 'everyone'
  /** Empty = that of the habit. */
  name: string
  /** Together: the sum of all counts, everyone: days per person. */
  target: number
  /** Like the next two only of a shared goal. */
  sum: number
  own: number
  contributors: number
  /** Only of a challenge that has started, in the order of the members. */
  people: { user: Member; days: number }[]
}
export interface GroupDetail extends Omit<Group, 'member_count'> {
  members: Member[]
  habits: GroupHabit[]
  shared: MemberProgress[]
  /** Running, upcoming, then the latest that have ended. */
  challenges: Challenge[]
  join_token?: string
}
