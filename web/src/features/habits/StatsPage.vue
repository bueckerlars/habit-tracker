<script setup lang="ts">
import { CalendarDays, ChevronRight } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { api } from '@/lib/api'
import { useLoad } from '@/lib/busy'
import { outdated, sent } from '@/lib/changes'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import type { Progress, Statistics } from '@/lib/types'
import GridScale from './GridScale.vue'
import WeekdayChart from './WeekdayChart.vue'
import YearGrid from './YearGrid.vue'
import { shareDays, shareText } from './format'

const COLOR = 'green'
const rolling = ref<Statistics>()
/** Stays until the days of another period are there. */
const grid = ref<{ year?: number; days: Statistics['days'] }>()
const habits = ref<Progress[]>()

const period = computed(() => String(grid.value?.year ?? 'rolling'))

let latest = 0
async function load(wanted = period.value) {
  const call = ++latest
  const year = wanted === 'rolling' ? undefined : Number(wanted)
  const stats = await api<Statistics>('GET', year ? `/stats?year=${year}` : '/stats')
  if (call !== latest) return
  if (!year) rolling.value = stats
  grid.value = { year, days: stats.days }
}
async function loadHabits() {
  habits.value = await api<Progress[]>('GET', '/habits')
}
// Together, so that a lost connection is reported once.
const [failed, loadAll] = useLoad(() => Promise.all([load(), loadHabits()]))
watch([today, outdated, sent], loadAll, { immediate: true })

const years = computed(() => {
  const current = Number(today.value.slice(0, 4))
  const first = Number(rolling.value?.first_day.slice(0, 4))
  return Array.from({ length: Math.max(1, current - first + 1) }, (_, i) => String(current - i))
})
</script>

<template>
  <PageHeader :title="t('stats')" :subtitle="t('statsText')">
    <Button v-if="rolling" variant="outline" size="lg" as-child
      ><RouterLink :to="`/review/${today.slice(0, 4)}`"><CalendarDays /> {{ t('review') }}</RouterLink></Button
    >
  </PageHeader>
  <PageSkeleton v-if="!rolling" :rows="2" :failed="failed" @retry="loadAll" />
  <EmptyState v-else-if="!rolling.first_day" :title="t('noStats')" :text="t('noStatsText')" />
  <div v-else-if="grid" class="grid grid-cols-[minmax(0,1fr)] gap-6">
    <Card>
      <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-4">
        <Select :model-value="period" @update:model-value="load(String($event))">
          <SelectTrigger :aria-label="t('period')"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="rolling">{{ t('lastYear') }}</SelectItem>
            <SelectItem v-for="y in years" :key="y" :value="y">{{ y }}</SelectItem>
          </SelectContent>
        </Select>
        <YearGrid
          :days="shareDays(grid.days)"
          :breaks="[]"
          :color="COLOR"
          :year="grid.year"
          :text="(day) => shareText(grid!.days[day])"
        />
        <div
          class="flex items-center justify-end gap-1 text-xs text-muted-foreground"
          :class="`habit-${COLOR}`"
          aria-hidden="true"
        >
          <GridScale />
        </div>
      </CardContent>
    </Card>
    <WeekdayChart v-if="rolling.weekdays" :weekdays="rolling.weekdays" :color="COLOR" />
  </div>
  <section v-if="rolling && habits?.length" class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-3">
    <h2 class="text-sm font-medium text-muted-foreground">{{ t('habits') }}</h2>
    <RouterLink
      v-for="habit in habits"
      :key="habit.id"
      :to="`/habits/${habit.id}`"
      class="flex items-center gap-3 rounded-xl border px-4 py-3 outline-none hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring"
    >
      <span class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted text-lg">{{
        habit.emoji
      }}</span>
      <span class="min-w-0 flex-1 truncate font-medium">{{ habit.name }}</span>
      <ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
    </RouterLink>
  </section>
</template>
