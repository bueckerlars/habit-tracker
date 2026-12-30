<script setup lang="ts">
import { Archive, Plus } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { today } from '@/lib/clock'
import { formatDay, t } from '@/lib/i18n'
import type { Progress } from '@/lib/types'
import HabitCard from './HabitCard.vue'
import HabitDialog from './HabitDialog.vue'

const habits = ref<Progress[]>()
const creating = ref(false)

async function load() {
  habits.value = await api<Progress[]>('GET', '/habits')
}
watch(today, load, { immediate: true })

const sections = computed(() => [
  { title: '', habits: habits.value?.filter((h) => h.due) ?? [] },
  { title: t('notDue'), habits: habits.value?.filter((h) => !h.due) ?? [] },
])

function update(habit: Progress) {
  habits.value = habits.value?.map((h) => (h.id === habit.id ? habit : h))
}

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
    <Button size="lg" @click="creating = true"><Plus /> {{ t('newHabit') }}</Button>
  </PageHeader>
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
</template>
