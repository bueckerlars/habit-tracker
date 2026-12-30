<script setup lang="ts">
import { ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import type { Habit, Place } from '@/lib/types'
import PlaceFields from './PlaceFields.vue'
import { placeOf } from './format'

/** For those who may not edit the habit. Everyone else finds the fields in HabitDialog. */
const props = defineProps<{
  habit: Habit
  /** A prop, because an emit is lost once the dialog is gone. Works with @changed. */
  onChanged: () => unknown
}>()
const open = defineModel<boolean>('open', { required: true })
const place = ref<Place>(placeOf())

let opening = 0 // so that a late answer does not close the dialog after it was opened again
watch(open, () => {
  opening++
  place.value = placeOf(props.habit)
})
const [busy, save] = useBusy(async () => {
  const current = opening
  await api('PUT', `/habits/${props.habit.id}/place`, place.value)
  if (current === opening) open.value = false
  toast.success(t('saved'))
  props.onChanged()
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="grid-cols-[minmax(0,1fr)]" :aria-describedby="undefined">
      <form class="grid grid-cols-[minmax(0,1fr)] gap-4" @submit.prevent="save">
        <DialogHeader>
          <DialogTitle class="wrap-break-word">{{ habit.emoji }} {{ habit.name }}</DialogTitle>
        </DialogHeader>
        <PlaceFields v-model="place" :quit="habit.rule.kind === 'quit'" />
        <DialogFooter
          ><Button type="submit" :disabled="busy">{{ t('save') }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
</template>
