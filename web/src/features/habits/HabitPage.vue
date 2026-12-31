<script setup lang="ts">
import { CalendarPlus, CalendarSearch, X } from '@lucide/vue'
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import BackButton from '@/components/BackButton.vue'
import EmptyState from '@/components/EmptyState.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { api, ApiError } from '@/lib/api'
import { useLoad } from '@/lib/busy'
import { outdated, sent } from '@/lib/changes'
import { today } from '@/lib/clock'
import { updateCopy } from '@/lib/copies'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { MemberProgress, Progress } from '@/lib/types'
import CheckControl from './CheckControl.vue'
import DayDialog from './DayDialog.vue'
import EntryDialog from './EntryDialog.vue'
import GridScale from './GridScale.vue'
import HabitMenu from './HabitMenu.vue'
import MilestoneList from './MilestoneList.vue'
import NoteList from './NoteList.vue'
import WeekdayChart from './WeekdayChart.vue'
import YearGrid from './YearGrid.vue'
import { scheduleText, streakText } from './format'

// Shows my own habit, or read-only that of a group member.
const { params, query } = useRoute()
const habit = ref<Progress>()
const gone = ref(false)
const username = ref('')
const day = ref<string>()
const period = ref('rolling')
const editable = computed(() => !params.user && !habit.value?.archived)

const [failed, load] = useLoad(async function read(): Promise<void> {
  const before = habit.value
  try {
    if (params.user) {
      const result = await api<MemberProgress>('GET', `/groups/${params.group}/habits/${params.id}/${params.user}`)
      username.value = result.user.username
      habit.value = result.habit
    } else {
      const loaded = await api<Progress>('GET', `/habits/${params.id}`)
      if (habit.value !== before) return read() // the answer can be from before that change
      habit.value = loaded
    }
    gone.value = false
  } catch (error) {
    if (!(error instanceof ApiError) || !['not_found', 'forbidden'].includes(error.message)) throw error
    habit.value = undefined
    gone.value = true
  }
})
watch([today, outdated], load, { immediate: true })
watch(
  sent,
  (h) => {
    if (h && h.id === habit.value?.id && !params.user) habit.value = h
  },
  { flush: 'sync' }, // before the change is forgotten, or the old count would show for a moment
)
watch(habit, (h) => {
  if (h && !params.user) void updateCopy(h)
})
watch(habit, () => {
  if (habit.value) document.title = `${habit.value.name} · Habit Tracker`
})
watch(
  habit,
  async () => {
    await nextTick() // the dialog must exist before its day changes
    if (typeof query.day === 'string') day.value = query.day
  },
  { once: true },
)

const years = computed(() => {
  const current = Number(today.value.slice(0, 4))
  const logged = Object.keys(habit.value?.days ?? {})
  const first = [habit.value?.since ?? today.value, ...logged].reduce(
    (min, d) => Math.min(min, Number(d.slice(0, 4))),
    current,
  )
  return Array.from({ length: current - first + 1 }, (_, i) => String(current - i))
})
const stats = computed(
  () =>
    habit.value && [
      { label: t('currentStreak'), value: streakText(habit.value.rule, habit.value.current) },
      { label: t('longestStreak'), value: streakText(habit.value.rule, habit.value.longest) },
      { label: t(habit.value.since ? 'cleanTotal' : 'totalDays'), value: habit.value.total },
      { label: t('rate'), value: habit.value.rate < 0 ? '–' : `${habit.value.rate} %` },
    ],
)
const above = computed(() => (params.group ? `/groups/${params.group}` : habit.value?.archived ? '/archive' : '/'))
const backButton = useTemplateRef('backButton')
</script>

<template>
  <BackButton ref="backButton" :to="above" />
  <EmptyState v-if="gone" :title="t('habitMissing')" :text="t('habitMissingText')" />
  <PageSkeleton v-else-if="!habit" :failed="failed" @retry="load" />
  <div v-else class="grid grid-cols-[minmax(0,1fr)] gap-6">
    <header class="flex flex-wrap items-center gap-3">
      <span class="flex size-14 shrink-0 items-center justify-center overflow-hidden rounded-2xl bg-muted text-3xl">{{
        habit.emoji
      }}</span>
      <div class="min-w-0 flex-1">
        <h1 class="text-2xl font-semibold tracking-tight wrap-break-word">{{ habit.name }}</h1>
        <p class="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <Badge v-if="username" variant="secondary">{{ username }}</Badge>
          <Badge v-if="habit.paused" variant="secondary">{{ t('paused') }}</Badge>
          <Badge v-if="habit.archived" variant="secondary">{{ t('archive') }}</Badge>
          <Badge v-if="habit.group_name" variant="secondary">{{ habit.group_name }}</Badge>
          {{ scheduleText(habit.rule) }}
        </p>
      </div>
      <CheckControl v-if="editable" :habit="habit" @updated="habit = $event" @edit="day = today" />
      <HabitMenu v-if="!params.user" :habit="habit" @changed="load" @removed="backButton?.back()" />
    </header>
    <p v-if="habit.description" class="text-sm whitespace-pre-line">{{ habit.description }}</p>

    <dl class="grid grid-cols-2 gap-3 md:grid-cols-4">
      <Card v-for="s in stats" :key="s.label" size="sm">
        <CardContent>
          <dt class="text-xs text-muted-foreground">{{ s.label }}</dt>
          <dd class="mt-1 text-xl font-semibold">{{ s.value }}</dd>
        </CardContent>
      </Card>
    </dl>

    <Card>
      <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-4">
        <div class="flex items-center justify-between gap-2">
          <Select v-model="period">
            <SelectTrigger :aria-label="t('period')"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="rolling">{{ t('lastYear') }}</SelectItem>
              <SelectItem v-for="y in years" :key="y" :value="y">{{ y }}</SelectItem>
            </SelectContent>
          </Select>
          <Button v-if="editable" variant="outline" @click="day = today"><CalendarPlus /> {{ t('editDay') }}</Button>
          <Button v-else variant="outline" @click="day = today"><CalendarSearch /> {{ t('viewDay') }}</Button>
        </div>
        <YearGrid
          :days="habit.days"
          :notes="habit.notes"
          :breaks="habit.breaks"
          :since="habit.since"
          :color="habit.color"
          :unit="habit.unit"
          :year="period === 'rolling' ? undefined : Number(period)"
          :interactive="editable ? 'all' : 'entries'"
          large
          @select="day = $event"
        />
        <div
          class="flex items-center justify-end gap-1 text-xs text-muted-foreground"
          :class="`habit-${habit.color}`"
          aria-hidden="true"
        >
          <template v-if="habit.since">
            <span class="size-3 rounded-[3px] bg-(--habit)" />
            {{ t('clean') }}
            <span class="ml-3 flex size-3 items-center justify-center rounded-[3px] border border-foreground"
              ><X class="size-2.5 text-foreground" :stroke-width="3"
            /></span>
            {{ t('relapse') }}
          </template>
          <template v-else>
            <GridScale />
          </template>
          <template v-if="habit.breaks.length">
            <span class="ml-3 size-3 rounded-[3px] border border-foreground/25" />
            {{ t('paused') }}
          </template>
        </div>
      </CardContent>
    </Card>
    <MilestoneList :habit="habit" />
    <WeekdayChart v-if="habit.weekdays" :weekdays="habit.weekdays" :color="habit.color" :kind="habit.rule.kind" />
    <NoteList v-if="habit.notes" :notes="habit.notes" @select="day = $event" />
    <EntryDialog
      v-if="!editable"
      v-model:day="day"
      :habit="habit"
      :user-id="Number(params.user ?? session.user!.id)"
      :username="username || session.user!.username"
    />
    <DayDialog v-else v-model:day="day" :habit="habit" @updated="habit = $event" />
  </div>
</template>
