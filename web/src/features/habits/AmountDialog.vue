<script setup lang="ts">
import { ref, watch } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { t } from '@/lib/i18n'
import type { Habit } from '@/lib/types'
import { MAX_COUNT } from './format'

defineProps<{ habit: Habit }>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ add: [amount: number] }>()
const amount = ref<number | ''>('')
watch(open, () => {
  amount.value = ''
})
function add() {
  emit('add', Number(amount.value))
  open.value = false
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent :aria-describedby="undefined">
      <form class="grid gap-4" @submit.prevent="add">
        <DialogHeader>
          <DialogTitle>{{ habit.emoji }} {{ habit.name }}</DialogTitle>
        </DialogHeader>
        <div class="grid gap-2">
          <Label for="amount">{{ t('addSome') }} ({{ habit.unit }})</Label>
          <Input id="amount" v-model.number="amount" type="number" min="1" :max="MAX_COUNT" required />
        </div>
        <DialogFooter
          ><Button type="submit">{{ t('add') }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
</template>
