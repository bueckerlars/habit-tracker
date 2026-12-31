<script setup lang="ts">
import { Trash2 } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { today } from '@/lib/clock'
import { formatDay, t } from '@/lib/i18n'
import type { Break, Habit } from '@/lib/types'
import { isRunning } from './format'

const props = defineProps<{
  /** Without it, the dialog is only about breaks for all habits. */
  habit?: Habit
  /** A prop, because an emit is lost once the dialog is gone. Works with @changed. */
  onChanged: () => unknown
}>()
const open = defineModel<boolean>('open', { required: true })

const breaks = ref<Break[]>([])
const scope = ref('habit')
const from = ref('')
const until = ref('')
const deleting = ref<Break>()
const confirming = ref(false)
const latest = computed(() => `${Number(today.value.slice(0, 4)) + 2}${today.value.slice(4).replace('02-29', '02-28')}`)

let opening = 0 // so that late answers do not close the dialog after it was opened again
watch(open, async (isOpen) => {
  if (!isOpen) return
  opening++
  scope.value = 'habit'
  from.value = today.value
  until.value = ''
  breaks.value = []
  const all = await api<Break[]>('GET', '/breaks')
  breaks.value = all.filter((b) => !b.habit_id || b.habit_id === props.habit?.id)
})

/** Closes first, because the habit moves on the page and takes the dialog with it. */
const [busy, run] = useBusy(async (method: string, path: string, body?: unknown) => {
  const current = opening
  await api(method, `/breaks${path}`, body)
  if (current === opening) open.value = false
  props.onChanged()
})
async function add() {
  const habitId = scope.value === 'habit' ? (props.habit?.id ?? '') : ''
  await run('POST', '', { habit_id: habitId, from: from.value, until: until.value })
  toast.success(t('saved'))
}

const format = (day: string) => formatDay(day, { day: 'numeric', month: 'short', year: 'numeric' })
const range = (b: Break) =>
  b.from === b.until ? format(b.from) : `${format(b.from)} – ${b.until ? format(b.until) : t('openEnd')}`
const details = (b: Break) =>
  [isRunning(b, today.value) && t('runningBreak'), props.habit && (b.habit_id ? t('thisHabit') : t('allHabits'))]
    .filter(Boolean)
    .join(' · ')
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[calc(100dvh-2rem)] grid-cols-[minmax(0,1fr)] overflow-y-auto">
      <DialogHeader>
        <DialogTitle>{{ habit ? `${habit.emoji} ${habit.name}: ${t('break')}` : t('breakForAll') }}</DialogTitle>
        <DialogDescription>{{ t('breakText') }}</DialogDescription>
      </DialogHeader>
      <form class="grid gap-4" @submit.prevent="add">
        <ToggleGroup
          v-if="habit"
          type="single"
          variant="outline"
          class="w-full"
          :aria-label="t('breakScope')"
          :model-value="scope"
          @update:model-value="scope = ($event as string) || scope"
        >
          <ToggleGroupItem
            value="habit"
            class="flex-1 data-[state=on]:bg-primary! data-[state=on]:text-primary-foreground!"
            >{{ t('thisHabit') }}</ToggleGroupItem
          >
          <ToggleGroupItem
            value="all"
            class="flex-1 data-[state=on]:bg-primary! data-[state=on]:text-primary-foreground!"
            >{{ t('allHabits') }}</ToggleGroupItem
          >
        </ToggleGroup>
        <div class="grid gap-4 sm:grid-cols-2">
          <div class="grid gap-2">
            <Label for="break-from">{{ t('breakFrom') }}</Label>
            <Input id="break-from" v-model="from" type="date" required min="2000-01-01" :max="latest" />
          </div>
          <div class="grid gap-2">
            <Label for="break-until"
              >{{ t('breakUntil') }} <span class="font-normal text-muted-foreground">({{ t('optional') }})</span></Label
            >
            <Input
              id="break-until"
              v-model="until"
              type="date"
              :min="from"
              :max="latest"
              aria-describedby="break-until-hint"
            />
          </div>
          <p id="break-until-hint" class="-mt-2 text-xs text-muted-foreground sm:col-span-2">
            {{ t('breakUntilHint') }}
          </p>
        </div>
        <Button type="submit" class="sm:justify-self-end" :disabled="busy">{{ t('addBreak') }}</Button>
      </form>
      <section v-if="breaks.length" class="grid gap-2 border-t pt-4">
        <h3 class="text-sm font-medium">{{ t('breaks') }}</h3>
        <ul class="grid gap-1">
          <li v-for="b in breaks" :key="b.id" class="flex min-h-10 items-center gap-2">
            <span class="min-w-0 flex-1 text-sm">
              {{ range(b) }}
              <span class="block text-xs text-muted-foreground">{{ details(b) }}</span>
            </span>
            <Button
              v-if="isRunning(b, today)"
              variant="outline"
              :aria-label="`${t('endBreak')}: ${range(b)}`"
              :disabled="busy"
              @click="run('POST', `/${b.id}/end`)"
              >{{ t('endBreak') }}</Button
            >
            <Button
              variant="ghost"
              size="icon"
              :aria-label="`${t('deleteBreak')}: ${range(b)}`"
              :disabled="busy"
              @click="((deleting = b), (confirming = true))"
              ><Trash2
            /></Button>
          </li>
        </ul>
      </section>
      <ConfirmDialog
        v-model:open="confirming"
        :title="t('deleteBreakTitle')"
        :text="t('deleteBreakText')"
        :action="t('delete')"
        @confirm="run('DELETE', `/${deleting!.id}`)"
      />
    </DialogContent>
  </Dialog>
</template>
