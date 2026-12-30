<script setup lang="ts">
import { computed } from 'vue'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { t, weekdayName } from '@/lib/i18n'
import type { Rule, Share } from '@/lib/types'

const props = defineProps<{
  /** Monday first. */
  weekdays: Share[]
  color: string
  /** Of the one habit, if it is about one. */
  kind?: Rule['kind']
}>()

const text = computed(() =>
  t(props.kind === 'quit' ? 'weekdayRelapses' : props.kind === 'weekly' ? 'weekdaySpread' : 'weekdayShare'),
)
const bars = computed(() => {
  const shares = props.weekdays.map((d) => (d.of ? d.done / d.of : 0))
  // Shares of the seven days add up to 100 %, so the highest one gets the full height.
  const full = props.kind === 'weekly' || props.kind === 'quit' ? Math.max(...shares) : 1
  return props.weekdays.map((d, i) => ({
    name: weekdayName(i),
    value: props.kind === 'quit' ? d.done : d.of ? `${Math.round(shares[i]! * 100)} %` : '–',
    detail: props.kind !== 'quit' && d.of ? t('doneOf', d.done, d.of) : undefined,
    height: `${(100 * shares[i]!) / full}%`,
  }))
})
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle
        ><h2>{{ t('byWeekday') }}</h2></CardTitle
      >
      <CardDescription>{{ text }}</CardDescription>
    </CardHeader>
    <CardContent>
      <dl class="grid grid-cols-7" :class="`habit-${color}`">
        <div v-for="b in bars" :key="b.name" class="flex flex-col text-center text-xs" :title="b.detail">
          <dt class="order-last pt-1.5 text-muted-foreground">{{ b.name }}</dt>
          <dd class="flex h-36 flex-col justify-end border-b pt-5">
            <span class="pb-1 whitespace-nowrap">{{ b.value }}</span>
            <!-- The number stands on top of the bar, which must not shrink to make room for it.
                 Relapses do not get the habit color: in the grid that means a clean day. -->
            <span
              class="mx-auto w-6 shrink-0 rounded-t"
              :class="kind === 'quit' ? 'bg-foreground' : 'bg-(--habit)'"
              :style="{ height: b.height }"
            />
          </dd>
        </div>
      </dl>
    </CardContent>
  </Card>
</template>
