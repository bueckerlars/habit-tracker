<script setup lang="ts">
import { Check, Plus, X } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { api, ApiError, isOffline, offline } from '@/lib/api'
import { changeOf, drop, keep, postpone, sync } from '@/lib/changes'
import { today } from '@/lib/clock'
import { amountText, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Progress } from '@/lib/types'
import AmountDialog from './AmountDialog.vue'
import { isCounted, MAX_COUNT, stepLabel, stepped, valuesOf } from './format'

const props = defineProps<{
  habit: Progress
  /** A prop, because an emit is lost when the page is left right after a tap. Works with @updated. */
  onUpdated: (habit: Progress) => unknown
}>()
const emit = defineEmits<{ edit: [] }>()

const unsent = computed(() => changeOf(props.habit.id, today.value))
const saved = computed(() => unsent.value?.count ?? props.habit.days[today.value]?.count ?? 0)
const count = ref(saved.value)
const values = computed(() => valuesOf(props.habit))
const target = computed(() => values.value.target)
const quit = computed(() => props.habit.rule.kind === 'quit')
const done = computed(() => count.value >= target.value)
const counted = computed(() => isCounted(props.habit))
const status = computed(() => `${amountText(count.value)}/${amountText(target.value, props.habit.unit)}`)

// Taps show at once and are sent in order. While newer taps are waiting, answers
// are only remembered, so that a failure falls back to what the server really has.
// Without a connection the latest tap stays on the device and is sent later.
let queue = Promise.resolve()
let latest = 0
let answer: Progress | undefined
const confirming = ref(false)
watch([saved, today], () => {
  count.value = saved.value
})

function set(value: number, discard = false) {
  const turn = ++latest
  count.value = value
  const day = today.value
  let change = keep(props.habit, day, value, discard)
  const request = queue.then(async () => {
    if (session.user?.id !== change.user) return postpone(change)
    // Made again, because the request before can have arrived late although it seemed lost.
    if (turn === latest) change = keep(props.habit, day, value, discard)
    try {
      if (offline.value) throw new ApiError('offline')
      const path = `/habits/${props.habit.id}/days/${day}`
      answer = await api<Progress>('PUT', path, { count: value, discard }, 10_000)
      drop(change)
    } catch (error) {
      if (isOffline(error)) {
        postpone(change)
        void sync()
        return
      }
      if (error instanceof ApiError && error.message === 'login_required') postpone(change)
      else drop(change)
      if (!(error instanceof ApiError) || error.message !== 'entry_in_use') throw error
      if (turn === latest) confirming.value = true
    } finally {
      if (turn === latest) {
        count.value = answer && !unsent.value ? (answer.days[today.value]?.count ?? 0) : saved.value
        if (answer) props.onUpdated(answer)
        answer = undefined
      }
    }
  })
  queue = request.catch(() => {})
  return request
}
// The day dialog loads the count from the server, so taps have to arrive first.
const edit = () => queue.then(() => emit('edit'))
const main = () => set(counted.value ? stepped(props.habit, count.value, 1) : done.value ? 0 : 1)
const add = (amount: number) => set(Math.min(MAX_COUNT, count.value + amount))
const choosing = ref(false)
const round = computed(() => [
  'flex size-11 items-center justify-center rounded-full border-2 transition outline-none focus-visible:ring-3 focus-visible:ring-ring/50 active:scale-95',
  done.value ? 'border-(--habit) bg-(--habit) text-white' : 'hover:border-(--habit)',
])
</script>

<template>
  <div
    class="grid max-w-full shrink-0 grid-cols-[minmax(0,1fr)] justify-items-end gap-1"
    :class="[`habit-${habit.color}`, quit && 'max-sm:order-last max-sm:w-full']"
  >
    <div class="flex max-w-full items-center gap-1.5">
      <button
        v-if="counted"
        type="button"
        class="grid h-11 min-w-11 grid-cols-[minmax(0,1fr)] content-center justify-items-end rounded-lg px-1.5 leading-tight tabular-nums transition outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
        :aria-label="`${habit.name}: ${t('editToday')} (${status})`"
        @click="edit"
      >
        <span class="font-medium">{{ amountText(count) }}</span>
        <span class="max-w-full truncate text-xs text-muted-foreground"
          >/ {{ amountText(target) }}<span v-if="habit.unit" class="max-sm:hidden">{{ ` ${habit.unit}` }}</span></span
        >
      </button>
      <button
        v-if="quit"
        type="button"
        class="flex h-11 items-center gap-1 rounded-full border-2 px-3 text-sm font-medium transition outline-none hover:border-foreground/50 focus-visible:ring-3 focus-visible:ring-ring/50 active:scale-95"
        :class="done ? 'border-foreground/50 bg-muted' : 'text-muted-foreground'"
        :aria-label="`${habit.name}: ${t(done ? 'undoRelapse' : 'logRelapse')}`"
        :aria-pressed="done"
        @click="main"
      >
        <X v-if="done" class="size-4" /> {{ t('relapse') }}
      </button>
      <DropdownMenu v-else-if="habit.unit">
        <DropdownMenuTrigger as-child>
          <button type="button" :class="round" :aria-label="`${habit.name}: ${t('addSome')} (${status})`">
            <Plus class="size-5" />
          </button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-auto">
          <DropdownMenuItem v-for="(amount, i) in [values.step, ...values.amounts]" :key="i" @select="add(amount)">{{
            amountText(amount, habit.unit)
          }}</DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem @select="choosing = true">{{ t('otherAmount') }}</DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <button
        v-else
        type="button"
        :class="round"
        :aria-label="`${habit.name}: ${counted ? `${stepLabel(habit, 1)} (${status})` : done ? t('markUndone') : t('markDone')}`"
        :aria-pressed="counted ? undefined : done"
        @click="main"
      >
        <Plus v-if="counted" class="size-5" />
        <Check v-else class="size-5" :class="!done && 'text-muted-foreground/50'" :stroke-width="3" />
      </button>
    </div>
    <span v-if="unsent && (offline || !unsent.live)" class="text-[11px] text-muted-foreground">{{ t('notSent') }}</span>
    <AmountDialog v-model:open="choosing" :habit="habit" @add="add" />
    <ConfirmDialog
      v-model:open="confirming"
      :title="t('deleteEntry')"
      :text="t('deleteEntryText')"
      :action="t('delete')"
      @confirm="set(0, true)"
    />
  </div>
</template>
