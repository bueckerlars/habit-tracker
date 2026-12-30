<script setup lang="ts">
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { today } from '@/lib/clock'
import { amountText, t } from '@/lib/i18n'
import type { Progress } from '@/lib/types'
import EntryDetails from './EntryDetails.vue'
import { cleanOn } from './format'

// Shows a day that cannot be edited: of someone else, or in the archive.
defineProps<{ habit: Progress; userId: number; username: string }>()
/** The selected day; the dialog is open while it is set. */
const day = defineModel<string>('day')
defineEmits<{ changed: [] }>()
</script>

<template>
  <Dialog :open="!!day" @update:open="day = undefined">
    <DialogContent class="max-h-[calc(100dvh-2rem)] grid-cols-[minmax(0,1fr)] overflow-y-auto sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ habit.emoji }} {{ habit.name }}</DialogTitle>
        <DialogDescription>{{ username }}</DialogDescription>
      </DialogHeader>
      <div class="grid gap-2">
        <Label for="day">{{ t('date') }}</Label>
        <Input
          id="day"
          :model-value="day"
          type="date"
          min="2000-01-01"
          :max="today"
          @change="day = ($event.target as HTMLInputElement).value || day"
        />
      </div>
      <p v-if="habit.rule.kind === 'quit' && habit.days[day ?? '']">{{ t('relapse') }}</p>
      <p v-else-if="cleanOn(habit, day ?? '', today)">{{ t('clean') }}</p>
      <p v-else>
        {{ habit.days[day ?? ''] ? `${t('count')}: ${amountText(habit.days[day!]!.count, habit.unit)}` : t('nothing') }}
      </p>
      <div v-if="habit.notes?.[day ?? '']" class="grid gap-1">
        <h3 class="text-sm font-medium">
          {{ t('note') }} <span class="font-normal text-muted-foreground">({{ t('noteHint') }})</span>
        </h3>
        <p class="text-sm wrap-break-word whitespace-pre-line">{{ habit.notes[day!] }}</p>
      </div>
      <EntryDetails
        v-if="day && habit.days[day]"
        class="border-t pt-4"
        :habit-id="habit.id"
        :user-id="userId"
        :day="day"
        :archived="habit.archived"
        @changed="$emit('changed')"
      />
    </DialogContent>
  </Dialog>
</template>
