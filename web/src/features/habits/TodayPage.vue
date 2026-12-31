<script setup lang="ts">
import { Archive, Pause, Plus } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { api, loadOrCopy, offline } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { changeOf, outdated, sent, waiting } from '@/lib/changes'
import { dayAt, overtime, today } from '@/lib/clock'
import { chosenCategory, ownHabits as habits, updateCopy } from '@/lib/copies'
import { formatDay, locale, t } from '@/lib/i18n'
import { celebrate } from '@/lib/milestones'
import { session } from '@/lib/session'
import type { Break, Progress, User } from '@/lib/types'
import BreakDialog from './BreakDialog.vue'
import HabitCard from './HabitCard.vue'
import HabitDialog from './HabitDialog.vue'
import { categoriesOf, categoryKey, isRunning, timesOfDay, timeText } from './format'

const loadedAt = ref(new Date())
const creating = ref(false)
const pausing = ref(false)
const isQuit = (h: Progress) => h.rule.kind === 'quit'
/** Breaks do not apply to habits to quit. */
const pausable = computed(() => habits.value?.filter((h) => !isQuit(h)) ?? [])
const allPaused = computed(() => !!pausable.value.length && pausable.value.every((h) => h.paused))

let updates = 0
const [failed, load] = useLoad(async function read(): Promise<void> {
  const before = updates
  const { data, at } = await loadOrCopy<Progress[]>('/habits')
  if (updates !== before) return read() // the answer can be from before that change
  // An older copy lacks these.
  habits.value = data.map((h) => Object.assign({ time_of_day: '', category: '', unit: '', step: 1, amounts: [] }, h))
  loadedAt.value = new Date(at)
  // Habits to quit reach milestones without a tap, unless a relapse is still waiting to be sent.
  for (const h of habits.value) if (isQuit(h) && !changeOf(h.id, today.value)) void celebrate(h, dayAt(loadedAt.value))
})
watch([today, outdated], load, { immediate: true })
const loadedText = computed(() => {
  const old = dayAt(loadedAt.value) !== today.value
  return loadedAt.value.toLocaleString(locale.value, { dateStyle: old ? 'medium' : undefined, timeStyle: 'short' })
})

const categories = computed(() => categoriesOf(habits.value ?? []))
/** All if no habit has the chosen category any more. */
const category = computed(() => categories.value.map(categoryKey).find((c) => c === chosenCategory.value) ?? '')

const sections = computed(() => {
  const shown = habits.value?.filter((h) => !category.value || categoryKey(h.category) === category.value) ?? []
  const due = shown.filter((h) => h.due)
  const timed = due.some((h) => h.time_of_day)
  return [
    ...timesOfDay.map((time) => ({
      title: timed ? timeText(time) : '',
      habits: due.filter((h) => h.time_of_day === time),
      faded: false,
    })),
    { title: t('quitting'), habits: shown.filter(isQuit), faded: false },
    { title: t('notDue'), habits: shown.filter((h) => !h.due && !isQuit(h)), faded: true },
  ]
})

function created() {
  chosenCategory.value = '' // or the new habit could be hidden
  return load()
}

function update(habit: Progress) {
  updates++
  const before = habits.value?.find((h) => h.id === habit.id)?.days[today.value]
  // Only the tap that completes the day, not a change of another day.
  if (!isQuit(habit) && before?.level !== 4) void celebrate(habit, today.value)
  void updateCopy(habit)
}
// Before the change is forgotten, or the old count would show for a moment.
watch(sent, (h) => h && update(h), { flush: 'sync' })

const [endingDay, endDay] = useBusy(async () => {
  session.user = await api<User>('PUT', '/me/day', { day: today.value })
  toast.success(t('dayEnded'), {
    duration: 10_000,
    action: { label: t('undo'), onClick: async () => (session.user = await api<User>('DELETE', '/me/day')) },
  })
})

/** Ends the break for all habits, or without one those of the single habits. */
const [ending, endBreak] = useBusy(async () => {
  const running = (await api<Break[]>('GET', '/breaks')).filter((b) => isRunning(b, today.value))
  const forAll = running.filter((b) => !b.habit_id)
  const listed = running.filter((b) => habits.value?.some((h) => h.id === b.habit_id))
  try {
    for (const b of forAll.length ? forAll : listed) await api('POST', `/breaks/${b.id}/end`)
  } finally {
    await load()
  }
})

/** Swaps places with the neighbor in the same section. Those between them stay where they are. */
async function move(section: Progress[], index: number, offset: number) {
  const ids = habits.value!.map((h) => h.id)
  const a = ids.indexOf(section[index]!.id)
  const b = ids.indexOf(section[index + offset]!.id)
  ;[ids[a], ids[b]] = [ids[b]!, ids[a]!]
  await api('PUT', '/habits/order', { ids })
  await load()
}
</script>

<template>
  <PageHeader :title="t('today')" :subtitle="formatDay(today, { weekday: 'long', day: 'numeric', month: 'long' })">
    <Button variant="ghost" size="lg" as-child
      ><RouterLink to="/archive" :title="t('archive')"
        ><Archive /> <span class="max-sm:sr-only">{{ t('archive') }}</span></RouterLink
      ></Button
    >
    <Button
      v-if="pausable.length"
      variant="ghost"
      size="lg"
      :title="t('breakForAll')"
      :aria-label="t('breakForAll')"
      @click="pausing = true"
      ><Pause /> <span class="max-sm:sr-only">{{ t('break') }}</span></Button
    >
    <Button size="lg" :aria-label="t('newHabit')" @click="creating = true"
      ><Plus /> <span class="sm:hidden">{{ t('new') }}</span><span class="max-sm:hidden">{{
        t('newHabit')
      }}</span></Button
    >
  </PageHeader>
  <p v-if="habits && (offline || waiting.length)" class="mb-6 text-sm text-muted-foreground" role="status">
    <span v-if="offline" class="block">{{ t('offlineSince', loadedText) }}</span>
    <span v-if="waiting.length" class="block">{{ t('waitingChanges', waiting.length) }}</span>
  </p>
  <div v-if="overtime" class="mb-6 flex items-center justify-between gap-3 rounded-xl border p-4">
    <p>
      {{ t('overtime', formatDay(today, { weekday: 'long' })) }}
      <span v-if="offline" id="end-day-offline" class="block text-sm text-muted-foreground">{{
        t('endDayOffline')
      }}</span>
    </p>
    <Button
      variant="outline"
      :disabled="endingDay || offline"
      :aria-describedby="offline ? 'end-day-offline' : undefined"
      @click="endDay"
      >{{ t('endDay') }}</Button
    >
  </div>
  <div v-if="allPaused" class="mb-6 flex items-center justify-between gap-3 rounded-xl border p-4">
    <p>{{ t('allPaused') }}</p>
    <Button variant="outline" :disabled="ending" @click="endBreak">{{ t('endBreak') }}</Button>
  </div>
  <PageSkeleton v-if="!habits" :failed="failed" @retry="load" />
  <EmptyState v-else-if="!habits.length" :title="t('noHabits')" :text="t('noHabitsText')">
    <Button size="lg" @click="creating = true"><Plus /> {{ t('newHabit') }}</Button>
  </EmptyState>
  <div v-if="categories.length" role="group" :aria-label="t('filterCategory')" class="mb-6 flex flex-wrap gap-2">
    <Button
      v-for="c in ['', ...categories]"
      :key="c"
      :variant="categoryKey(c) === category ? 'default' : 'outline'"
      :aria-pressed="categoryKey(c) === category"
      @click="chosenCategory = categoryKey(c)"
      >{{ c || t('all') }}</Button
    >
  </div>
  <template v-for="(section, s) in sections" :key="s">
    <section v-if="section.habits.length" class="mb-8 grid grid-cols-[minmax(0,1fr)] gap-4">
      <h2 v-if="section.title" class="text-sm font-medium text-muted-foreground">{{ section.title }}</h2>
      <HabitCard
        v-for="(habit, i) in section.habits"
        :key="habit.id"
        :habit="habit"
        :class="section.faded && 'opacity-70 transition-opacity focus-within:opacity-100 hover:opacity-100'"
        :can-move-up="i > 0"
        :can-move-down="i < section.habits.length - 1"
        @updated="update"
        @reload="load"
        @move="move(section.habits, i, $event)"
      />
    </section>
  </template>
  <HabitDialog v-model:open="creating" @saved="created" />
  <BreakDialog v-model:open="pausing" @changed="load" />
</template>
