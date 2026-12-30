<script setup lang="ts">
import { Check, Minus, Plus } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { api, ApiError, isOffline, offline } from '@/lib/api'
import { changeOf, drop, keep, postpone, sync } from '@/lib/changes'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Progress } from '@/lib/types'

const props = defineProps<{ habit: Progress }>()
const emit = defineEmits<{ updated: [habit: Progress] }>()

const unsent = computed(() => changeOf(props.habit.id, today.value))
const saved = computed(() => unsent.value?.count ?? props.habit.days[today.value]?.count ?? 0)
const count = ref(saved.value)
const target = computed(() => props.habit.rule.target)
const done = computed(() => count.value >= target.value)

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
        if (answer) emit('updated', answer)
        answer = undefined
      }
    }
  })
  queue = request.catch(() => {})
  return request
}
const main = () => set(target.value > 1 ? count.value + 1 : done.value ? 0 : 1)
</script>

<template>
  <div class="grid shrink-0 justify-items-end gap-1" :class="`habit-${habit.color}`">
    <div class="flex items-center gap-1.5">
      <Button
        v-if="target > 1 && count > 0"
        variant="ghost"
        size="icon-lg"
        class="rounded-full"
        :aria-label="`${habit.name}: ${t('decrease')}`"
        @click="set(count - 1)"
      >
        <Minus />
      </Button>
      <button
        type="button"
        class="flex h-11 min-w-11 items-center justify-center gap-1 rounded-full border-2 text-sm font-medium tabular-nums transition outline-none focus-visible:ring-3 focus-visible:ring-ring/50 active:scale-95"
        :class="[done ? 'border-(--habit) bg-(--habit) text-white' : 'hover:border-(--habit)', target > 1 && 'px-3']"
        :aria-label="`${habit.name}: ${target > 1 ? `${t('increase')} (${count}/${target})` : done ? t('markUndone') : t('markDone')}`"
        :aria-pressed="target > 1 ? undefined : done"
        @click="main"
      >
        <template v-if="target > 1">{{ count }}/{{ target }} <Plus class="size-4" /></template>
        <Check v-else class="size-5" :class="!done && 'text-muted-foreground/50'" :stroke-width="3" />
      </button>
    </div>
    <span v-if="unsent && (offline || !unsent.live)" class="text-[11px] text-muted-foreground">{{ t('notSent') }}</span>
    <ConfirmDialog
      v-model:open="confirming"
      :title="t('deleteEntry')"
      :text="t('deleteEntryText')"
      :action="t('delete')"
      @confirm="set(0, true)"
    />
  </div>
</template>
