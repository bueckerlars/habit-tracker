<script setup lang="ts">
import { Check, MoreVertical, Pencil, Trash2 } from '@lucide/vue'
import { computed } from 'vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { today } from '@/lib/clock'
import { amountText, formatDay, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Challenge, GroupHabit } from '@/lib/types'
import { daysIn, goalText } from './challenge'
import JoinHabitDialog from './JoinHabitDialog.vue'

const props = defineProps<{
  challenge: Challenge
  habit: GroupHabit
  canEdit: boolean
  join: (previous?: number) => Promise<void>
}>()
defineEmits<{ edit: []; remove: [] }>()

const title = computed(() => props.challenge.name || props.habit.name)
const together = computed(() => props.challenge.kind === 'together')
const upcoming = computed(() => props.challenge.from > today.value)
const ended = computed(() => props.challenge.until < today.value)

const kind = computed(() =>
  [t(together.value ? 'sharedGoal' : 'challenge'), props.challenge.name && props.habit.name]
    .filter(Boolean)
    .join(' · '),
)
const time = computed(() => {
  const { from, until } = props.challenge
  // The year only where it is not the current one.
  const format = (day: string) =>
    formatDay(day, {
      day: 'numeric',
      month: 'short',
      year: day.slice(0, 4) === today.value.slice(0, 4) ? undefined : 'numeric',
    })
  const range = from === until ? format(from) : `${format(from)} – ${format(until)}`
  if (ended.value) return range
  if (props.habit.archived) return `${range} · ${t('inArchive')}`
  if (upcoming.value) return `${range} · ${t('startsIn', daysIn(today.value, from) - 1)}`
  return `${range} · ${t('daysLeft', daysIn(today.value, until))}`
})
const target = computed(() => {
  const { from, until, target } = props.challenge
  return together.value
    ? goalText(props.habit, target)
    : t('daysEach', target, daysIn(from, until), props.habit.rule.kind === 'quit')
})

const madeIt = computed(() => props.challenge.people.filter((p) => p.days >= props.challenge.target).length)
const reached = computed(() => together.value && props.challenge.sum >= props.challenge.target)
const result = computed(() => {
  if (reached.value) return t('reachedTogether')
  if (!ended.value) return ''
  return madeIt.value ? t('madeIt', madeIt.value, props.challenge.people.length) : t('notReached')
})

/** The sum of all, or my own days: a bar for each person would invite to compare. */
const bar = computed(() => {
  if (upcoming.value) return
  if (together.value) {
    const { sum, target } = props.challenge
    const text = t('doneOf', amountText(sum), goalText(props.habit, target))
    return { value: sum, label: title.value, text }
  }
  const me = props.challenge.people.find((p) => p.user.id === session.user?.id)
  if (!me || ended.value) return
  return {
    value: me.days,
    label: t('yourDays'),
    text: `${t('yourDays')}: ${t('doneOf', me.days, props.challenge.target)}`,
  }
})
</script>

<template>
  <Card>
    <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-4" :class="`habit-${habit.color}`">
      <div class="flex items-start gap-3">
        <span class="flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-muted text-xl">{{
          habit.emoji
        }}</span>
        <div class="min-w-0 flex-1">
          <h3 class="text-base font-medium wrap-anywhere">{{ title }}</h3>
          <p class="text-xs wrap-anywhere text-muted-foreground">{{ kind }}</p>
          <p class="text-xs text-muted-foreground">{{ time }}</p>
        </div>
        <DropdownMenu v-if="canEdit">
          <DropdownMenuTrigger as-child>
            <Button variant="ghost" size="icon" class="-mr-2" :aria-label="`${title}, ${kind}: ${t('more')}`"
              ><MoreVertical
            /></Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="w-48">
            <template v-if="!ended && !habit.archived">
              <DropdownMenuItem @select="$emit('edit')"><Pencil /> {{ t('edit') }}</DropdownMenuItem>
              <DropdownMenuSeparator />
            </template>
            <DropdownMenuItem variant="destructive" @select="$emit('remove')"
              ><Trash2 /> {{ t('delete') }}</DropdownMenuItem
            >
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      <p v-if="upcoming || !together" class="text-sm">{{ t('goalTarget') }}: {{ target }}</p>
      <div v-if="bar" class="grid gap-2">
        <p class="text-sm font-medium">{{ bar.text }}</p>
        <div
          class="h-2 overflow-hidden rounded-full bg-muted"
          role="progressbar"
          :aria-label="bar.label"
          :aria-valuetext="bar.text"
          aria-valuemin="0"
          :aria-valuemax="challenge.target"
          :aria-valuenow="Math.min(bar.value, challenge.target)"
        >
          <div
            class="h-full bg-(--habit)"
            :style="{ width: `${Math.min(100, (100 * bar.value) / challenge.target)}%` }"
          />
        </div>
        <p v-if="together" class="text-xs text-muted-foreground">
          <template v-if="habit.joined">{{ t('yourPart', goalText(habit, challenge.own)) }} · </template
          >{{ t('contributors', challenge.contributors) }}
        </p>
      </div>
      <p v-if="!together && habit.rule.kind === 'quit' && !upcoming && !ended" class="text-xs text-muted-foreground">
        {{ t('cleanTomorrow') }}
      </p>
      <p v-if="result" class="text-sm font-medium">{{ result }}</p>
      <ul v-if="challenge.people.length" class="grid grid-cols-[minmax(0,1fr)] gap-x-8 gap-y-1.5 sm:grid-cols-2">
        <li v-for="p in challenge.people" :key="p.user.id" class="flex items-center gap-2 text-sm">
          <UserAvatar :user="p.user" class="size-6 text-[10px]" />
          <span class="min-w-0 flex-1 truncate">
            {{ p.user.username }}
            <span v-if="p.user.id === session.user?.id" class="text-muted-foreground">({{ t('you') }})</span>
          </span>
          <Check
            v-if="p.days >= challenge.target"
            class="size-4 shrink-0"
            role="img"
            :aria-label="t('reachedTarget')"
          />
          <span class="shrink-0 tabular-nums">{{ t('doneOf', p.days, challenge.target) }}</span>
        </li>
      </ul>

      <div v-if="!habit.joined && !habit.archived && !ended" class="flex items-center gap-3">
        <p class="min-w-0 flex-1 text-sm text-muted-foreground">{{ t('joinChallenge') }}</p>
        <JoinHabitDialog :name="title" :previous="habit.previous" :quit="habit.rule.kind === 'quit'" :join="join" />
      </div>
    </CardContent>
  </Card>
</template>
