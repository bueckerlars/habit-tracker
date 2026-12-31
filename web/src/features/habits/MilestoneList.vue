<script setup lang="ts">
import { computed } from 'vue'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { formatDay, t } from '@/lib/i18n'
import type { Progress } from '@/lib/types'
import { streakText } from './format'

const props = defineProps<{ habit: Progress }>()

// Same steps as internal/domain/streak/milestones.go. The last one repeats.
function milestoneAfter(n: number) {
  const marks = props.habit.rule.kind === 'weekly' ? [4, 12, 26, 52] : [7, 30, 100, 365]
  for (const mark of marks) if (mark > n) return mark
  const last = marks[marks.length - 1]!
  return (Math.floor(n / last) + 1) * last
}

const upcoming = computed(() => {
  const counts = [props.habit.next_milestone]
  while (counts.length < 4) counts.push(milestoneAfter(counts[counts.length - 1]!))
  return counts
})
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle
        ><h2>{{ t('milestones') }}</h2></CardTitle
      >
    </CardHeader>
    <CardContent>
      <ul class="grid gap-3 text-sm">
        <li v-for="m in habit.milestones" :key="m.count" class="flex justify-between gap-3">
          {{ streakText(habit.rule, m.count) }}
          <time :datetime="m.day" class="text-muted-foreground">{{
            formatDay(m.day, { day: 'numeric', month: 'short', year: 'numeric' })
          }}</time>
        </li>
        <li v-for="(count, i) in upcoming" :key="count" class="flex justify-between gap-3 text-muted-foreground">
          {{ streakText(habit.rule, count) }}
          <span v-if="i === 0">{{ t('missing', streakText(habit.rule, count - habit.current)) }}</span>
        </li>
      </ul>
    </CardContent>
  </Card>
</template>
