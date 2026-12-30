<script setup lang="ts">
import { Check, Minus, Plus } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { api, ApiError } from '@/lib/api'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import type { Progress } from '@/lib/types'

const props = defineProps<{ habit: Progress }>()
const emit = defineEmits<{ updated: [habit: Progress] }>()

const saved = computed(() => props.habit.days[today.value]?.count ?? 0)
const count = ref(saved.value)
const target = computed(() => props.habit.rule.target)
const done = computed(() => count.value >= target.value)

// Taps show at once and are sent in order. While newer taps are waiting, answers
// are only remembered, so that a failure falls back to what the server really has.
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
  const request = queue.then(async () => {
    try {
      answer = await api<Progress>('PUT', `/habits/${props.habit.id}/days/${day}`, { count: value, discard })
    } catch (error) {
      if (!(error instanceof ApiError) || error.message !== 'entry_in_use') throw error
      if (turn === latest) confirming.value = true
    } finally {
      if (turn === latest) {
        count.value = answer ? (answer.days[today.value]?.count ?? 0) : saved.value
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
  <div class="flex shrink-0 items-center gap-1.5" :class="`habit-${habit.color}`">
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
    <ConfirmDialog
      v-model:open="confirming"
      :title="t('deleteEntry')"
      :text="t('deleteEntryText')"
      :action="t('delete')"
      @confirm="set(0, true)"
    />
  </div>
</template>
