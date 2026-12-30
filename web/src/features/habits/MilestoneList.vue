<script setup lang="ts">
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { formatDay, t } from '@/lib/i18n'
import type { Progress } from '@/lib/types'
import { streakText } from './format'

defineProps<{ habit: Progress }>()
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
        <li class="flex justify-between gap-3 text-muted-foreground">
          {{ streakText(habit.rule, habit.next_milestone) }}
          <span>{{ t('missing', streakText(habit.rule, habit.next_milestone - habit.current)) }}</span>
        </li>
      </ul>
    </CardContent>
  </Card>
</template>
