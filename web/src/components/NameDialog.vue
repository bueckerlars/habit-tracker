<script setup lang="ts">
import { ref, watch } from 'vue'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { t } from '@/lib/i18n'

const props = defineProps<{ title: string; name?: string; action: string; busy?: boolean }>()
const open = defineModel<boolean>('open', { required: true })
defineEmits<{ save: [name: string] }>()
const value = ref('')
watch(open, () => {
  value.value = props.name ?? ''
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent>
      <form class="grid gap-4" @submit.prevent="$emit('save', value)">
        <DialogHeader>
          <DialogTitle>{{ title }}</DialogTitle>
          <DialogDescription class="sr-only">{{ t('name') }}</DialogDescription>
        </DialogHeader>
        <Input v-model="value" :aria-label="t('name')" :placeholder="t('name')" required maxlength="60" />
        <DialogFooter
          ><Button type="submit" :disabled="busy">{{ action }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
</template>
