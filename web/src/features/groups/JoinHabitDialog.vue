<script setup lang="ts">
import { ref } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import type { PreviousHabit } from '@/lib/types'

/** `join` gets the habit whose history comes along, or nothing for a fresh start. */
const props = defineProps<{
  previous: PreviousHabit[]
  /** The days with an entry are relapses. */
  quit: boolean
  /** What is joined, for screen readers where several can be. */
  name: string
  join: (previous?: number) => Promise<void>
}>()
const open = ref(false)
const [busy, choose] = useBusy(async (previous?: number) => {
  await props.join(previous)
  open.value = false
})
const start = () => (props.previous.length ? (open.value = true) : choose())
</script>

<template>
  <Button :disabled="busy" :aria-label="`${t('join')}: ${name}`" @click="start">{{ t('join') }}</Button>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[90dvh] grid-cols-[minmax(0,1fr)] overflow-y-auto">
      <DialogHeader>
        <DialogTitle>{{ t('takeHistory') }}</DialogTitle>
        <DialogDescription>{{ t('takeHistoryText') }}</DialogDescription>
      </DialogHeader>
      <Button
        v-for="p in previous"
        :key="p.id"
        variant="outline"
        class="h-auto! min-w-0 justify-start gap-3 py-2.5 text-left"
        :disabled="busy"
        @click="choose(p.id)"
      >
        <span class="text-xl" aria-hidden="true">{{ p.emoji }}</span>
        <span class="grid min-w-0 flex-1">
          <span class="truncate">{{ p.name }}</span>
          <span class="font-normal text-muted-foreground">{{ t(quit ? 'relapses' : 'loggedDays', p.days) }}</span>
          <span v-if="p.differs" class="font-normal whitespace-normal">{{ t('historyDiffers') }}</span>
        </span>
      </Button>
      <Button variant="ghost" :disabled="busy" @click="choose()">{{ t('startFresh') }}</Button>
    </DialogContent>
  </Dialog>
</template>
