<script setup lang="ts">
import { Archive, Pause, Plus } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { api, loadOrCopy, offline } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { outdated, sent, waiting } from '@/lib/changes'
import { localDay, today } from '@/lib/clock'
import { updateCopy } from '@/lib/copies'
import { formatDay, locale, t } from '@/lib/i18n'
import type { Break, Progress } from '@/lib/types'
import BreakDialog from './BreakDialog.vue'
import HabitCard from './HabitCard.vue'
import HabitDialog from './HabitDialog.vue'
import { isRunning } from './format'

const habits = ref<Progress[]>()
const loadedAt = ref(new Date())
const creating = ref(false)
const pausing = ref(false)
const allPaused = computed(() => !!habits.value?.length && habits.value.every((h) => h.paused))

async function load(): Promise<void> {
  const before = sent.value
  const { data, at } = await loadOrCopy<Progress[]>('/habits')
  if (sent.value !== before) return load() // the answer can be from before that change
  habits.value = data
  loadedAt.value = new Date(at)
}
watch([today, outdated], load, { immediate: true })
const loadedText = computed(() => {
  const old = localDay(loadedAt.value) !== today.value
  return loadedAt.value.toLocaleString(locale.value, { dateStyle: old ? 'medium' : undefined, timeStyle: 'short' })
})

const sections = computed(() => [
  { title: '', habits: habits.value?.filter((h) => h.due) ?? [] },
  { title: t('notDue'), habits: habits.value?.filter((h) => !h.due) ?? [] },
])

function update(habit: Progress) {
  habits.value = habits.value?.map((h) => (h.id === habit.id ? habit : h))
  void updateCopy(habit)
}
// Before the change is forgotten, or the old count would show for a moment.
watch(sent, (h) => h && update(h), { flush: 'sync' })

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

/** Swaps places with the neighbor in the same section. */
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
    <Button v-if="habits?.length" variant="ghost" size="lg" :title="t('breakForAll')" @click="pausing = true"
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
  <div v-if="allPaused" class="mb-6 flex items-center justify-between gap-3 rounded-xl border p-4">
    <p>{{ t('allPaused') }}</p>
    <Button variant="outline" :disabled="ending" @click="endBreak">{{ t('endBreak') }}</Button>
  </div>
  <EmptyState v-if="habits && !habits.length" :title="t('noHabits')" :text="t('noHabitsText')">
    <Button size="lg" @click="creating = true"><Plus /> {{ t('newHabit') }}</Button>
  </EmptyState>
  <template v-for="(section, s) in sections" :key="s">
    <section v-if="section.habits.length" class="mb-8 grid grid-cols-[minmax(0,1fr)] gap-4">
      <h2 v-if="section.title" class="text-sm font-medium text-muted-foreground">{{ section.title }}</h2>
      <HabitCard
        v-for="(habit, i) in section.habits"
        :key="habit.id"
        :habit="habit"
        :class="s === 1 && 'opacity-70 transition-opacity focus-within:opacity-100 hover:opacity-100'"
        :can-move-up="i > 0"
        :can-move-down="i < section.habits.length - 1"
        @updated="update"
        @reload="load"
        @move="move(section.habits, i, $event)"
      />
    </section>
  </template>
  <HabitDialog v-model:open="creating" @saved="load" />
  <BreakDialog v-model:open="pausing" @changed="load" />
</template>
