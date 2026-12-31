<script setup lang="ts">
import { Minus, Plus } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { api, ApiError } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Habit, Progress } from '@/lib/types'
import EntryDetails from './EntryDetails.vue'
import { MAX_COUNT, stepLabel, stepped } from './format'

const props = defineProps<{ habit: Habit }>()
/** The selected day; the dialog is open while it is set. */
const day = defineModel<string>('day')
const emit = defineEmits<{ updated: [habit: Progress] }>()

const full = ref<Progress>() // the list only knows the last year, but any day can be picked here
const count = ref(0)
const note = ref('')
const confirming = ref(false)

const savedNote = (value = day.value) => full.value?.notes?.[value ?? ''] ?? ''
const view = ref(0) // changes with every day shown, so that late answers do not touch another one

watch(day, async (value, old) => {
  const current = ++view.value
  confirming.value = false
  const typed = value && old && note.value !== savedNote(old) ? note.value : ''
  if (value && !old) {
    full.value = undefined
    const loaded = await api<Progress>('GET', `/habits/${props.habit.id}`)
    if (current !== view.value) return
    full.value = loaded
  }
  count.value = full.value?.days[value ?? '']?.count ?? 0
  note.value = [savedNote(), typed].filter(Boolean).join('\n') // picking another date keeps what was typed
})

async function refresh() {
  emit('updated', await api<Progress>('GET', `/habits/${props.habit.id}`))
}

const saving = ref(0) // the view that is being saved
const [busy, save] = useBusy(async (discard: boolean) => {
  // Closing the dialog during a request resets these.
  const current = (saving.value = view.value)
  const path = `/habits/${props.habit.id}/days/${day.value}`
  const text = note.value
  const noteChanged = text !== savedNote()
  let updated: Progress
  try {
    updated = await api<Progress>('PUT', path, { count: Number(count.value), discard })
  } catch (error) {
    if (!(error instanceof ApiError) || error.message !== 'entry_in_use') throw error
    confirming.value = current === view.value
    return
  }
  try {
    if (noteChanged) updated = await api<Progress>('PUT', `${path}/note`, { text })
  } finally {
    emit('updated', updated) // the count is saved even if the note is not
  }
  if (current === view.value) day.value = undefined
})
const locked = computed(() => !full.value || (busy.value && saving.value === view.value))
</script>

<template>
  <Dialog :open="!!day" @update:open="day = undefined">
    <DialogContent class="max-h-[calc(100dvh-2rem)] grid-cols-[minmax(0,1fr)] overflow-y-auto sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ habit.emoji }} {{ habit.name }}</DialogTitle>
        <DialogDescription>{{ t('editDay') }}</DialogDescription>
      </DialogHeader>
      <form class="grid gap-4" @submit.prevent="save(false)">
        <div class="grid gap-2">
          <Label for="day">{{ t('date') }}</Label>
          <Input
            id="day"
            :model-value="day"
            type="date"
            required
            :min="full?.first_day || '2000-01-01'"
            :max="today"
            :disabled="locked"
            @change="day = ($event.target as HTMLInputElement).value || day"
          />
        </div>
        <div v-if="habit.rule.kind === 'quit'" class="flex items-center justify-between gap-3">
          <Label for="relapse">{{ t('relapseOnDay') }}</Label>
          <Switch
            id="relapse"
            :model-value="count > 0"
            :disabled="locked"
            @update:model-value="count = $event ? 1 : 0"
          />
        </div>
        <div v-else class="grid gap-2">
          <Label for="count"
            >{{ t('count') }}
            <span v-if="habit.unit" class="font-normal text-muted-foreground">({{ habit.unit }})</span></Label
          >
          <div class="flex gap-2">
            <Button
              type="button"
              variant="outline"
              size="icon"
              :aria-label="stepLabel(habit, -1)"
              :disabled="locked || count <= 0"
              @click="count = stepped(habit, Number(count), -1)"
              ><Minus
            /></Button>
            <Input
              id="count"
              v-model.number="count"
              :disabled="locked"
              type="number"
              min="0"
              :max="MAX_COUNT"
              required
              class="text-center"
            />
            <Button
              type="button"
              variant="outline"
              size="icon"
              :aria-label="stepLabel(habit, 1)"
              :disabled="locked"
              @click="count = stepped(habit, Number(count), 1)"
              ><Plus
            /></Button>
          </div>
        </div>
        <div class="grid gap-2">
          <Label for="note"
            >{{ t('note') }} <span class="font-normal text-muted-foreground">({{ t('noteHint') }})</span></Label
          >
          <Textarea id="note" v-model="note" :disabled="locked" maxlength="1000" rows="2" />
        </div>
        <Button type="submit" class="sm:justify-self-end" :disabled="!full || busy">{{ t('save') }}</Button>
      </form>
      <EntryDetails
        v-if="day && full?.days[day]"
        class="border-t pt-4"
        :habit-id="habit.id"
        :user-id="session.user!.id"
        :day="day"
        :archived="habit.archived"
        @changed="refresh"
      />
      <ConfirmDialog
        v-model:open="confirming"
        :title="t('deleteEntry')"
        :text="t('deleteEntryText')"
        :action="t('delete')"
        @confirm="save(true)"
      />
    </DialogContent>
  </Dialog>
</template>
