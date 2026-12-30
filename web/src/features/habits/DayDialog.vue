<script setup lang="ts">
import { Minus, Plus } from '@lucide/vue'
import { ref, watch } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { api, ApiError } from '@/lib/api'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Habit, Progress } from '@/lib/types'
import EntryDetails from './EntryDetails.vue'

const props = defineProps<{ habit: Habit }>()
/** The selected day; the dialog is open while it is set. */
const day = defineModel<string>('day')
const emit = defineEmits<{ updated: [habit: Progress] }>()

const full = ref<Progress>() // the list only knows the last year, but any day can be picked here
const count = ref(0)
const note = ref('')
const confirming = ref(false)

watch(day, async (value, old) => {
  if (value && !old) {
    full.value = undefined
    full.value = await api<Progress>('GET', `/habits/${props.habit.id}`)
  }
  count.value = full.value?.days[day.value ?? '']?.count ?? 0
  note.value = full.value?.notes?.[day.value ?? ''] ?? ''
})

async function refresh() {
  emit('updated', await api<Progress>('GET', `/habits/${props.habit.id}`))
}

async function save(discard: boolean) {
  // Closing the dialog during a request resets these.
  const path = `/habits/${props.habit.id}/days/${day.value}`
  const text = note.value
  const noteChanged = text !== (full.value?.notes?.[day.value ?? ''] ?? '')
  let updated: Progress
  try {
    updated = await api<Progress>('PUT', path, { count: Number(count.value), discard })
  } catch (error) {
    if (!(error instanceof ApiError) || error.message !== 'entry_in_use') throw error
    confirming.value = true
    return
  }
  try {
    if (noteChanged) updated = await api<Progress>('PUT', `${path}/note`, { text })
  } finally {
    emit('updated', updated) // the count is saved even if the note is not
  }
  day.value = undefined
}
</script>

<template>
  <Dialog :open="!!day" @update:open="day = undefined">
    <DialogContent class="max-h-[calc(100dvh-2rem)] grid-cols-[minmax(0,1fr)] overflow-y-auto">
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
            @change="day = ($event.target as HTMLInputElement).value || day"
          />
        </div>
        <div class="grid gap-2">
          <Label for="count">{{ t('count') }}</Label>
          <div class="flex gap-2">
            <Button
              type="button"
              variant="outline"
              size="icon"
              :aria-label="t('decrease')"
              :disabled="!full || count <= 0"
              @click="count--"
              ><Minus
            /></Button>
            <Input
              id="count"
              v-model.number="count"
              :disabled="!full"
              type="number"
              min="0"
              max="100000"
              required
              class="text-center"
            />
            <Button
              type="button"
              variant="outline"
              size="icon"
              :aria-label="t('increase')"
              :disabled="!full"
              @click="count++"
              ><Plus
            /></Button>
          </div>
        </div>
        <div class="grid gap-2">
          <Label for="note"
            >{{ t('note') }} <span class="font-normal text-muted-foreground">({{ t('noteHint') }})</span></Label
          >
          <Textarea id="note" v-model="note" :disabled="!full" maxlength="1000" rows="2" />
        </div>
        <Button type="submit" class="sm:justify-self-end" :disabled="!full">{{ t('save') }}</Button>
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
