<script setup lang="ts">
import { computed, ref, useId, useTemplateRef } from 'vue'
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
import { Label } from '@/components/ui/label'
import { isCounted, MAX_COUNT } from '@/features/habits/format'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import type { GroupHabit } from '@/lib/types'

/** `join` gets my own target, 0 for that of the group, and the habit whose history comes along, or nothing for a fresh start. */
const props = defineProps<{
  habit: GroupHabit
  /** What is joined, for screen readers where several can be. */
  name: string
  join: (target: number, previous?: string) => Promise<void>
}>()
const id = useId()
const open = ref(false)
const form = useTemplateRef<HTMLFormElement>('form')
const target = ref<number | ''>('')
const offered = ref(0) // the target of the group when the dialog opened
const quit = computed(() => props.habit.rule.kind === 'quit')
const counted = computed(() => !quit.value && isCounted(props.habit)) // for a simple checkmark nobody needs another target
const [busy, choose] = useBusy(async (previous?: string) => {
  if (open.value && !form.value?.reportValidity()) return
  const own = open.value && counted.value && target.value !== offered.value ? Number(target.value) : 0
  await props.join(own, previous)
  open.value = false
})
function start() {
  if (!counted.value && !props.habit.previous.length) return choose()
  target.value = offered.value = props.habit.rule.target
  open.value = true
}
</script>

<template>
  <Button :disabled="busy" :aria-label="`${t('join')}: ${name}`" @click="start">{{ t('join') }}</Button>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[90dvh] grid-cols-[minmax(0,1fr)] overflow-y-auto">
      <!-- With a history, Enter does nothing, because it must not choose one. -->
      <form ref="form" class="grid grid-cols-[minmax(0,1fr)] gap-4" @submit.prevent="habit.previous.length || choose()">
        <DialogHeader>
          <DialogTitle class="wrap-break-word">{{
            counted ? `${habit.emoji} ${habit.name}` : t('takeHistory')
          }}</DialogTitle>
          <DialogDescription>{{ t(counted ? 'joinTargetText' : 'takeHistoryText') }}</DialogDescription>
        </DialogHeader>
        <div v-if="counted" class="grid gap-2">
          <Label :for="id">{{ t('target') }}{{ habit.unit && ` (${habit.unit})` }}</Label>
          <Input :id="id" v-model.number="target" type="number" min="1" :max="MAX_COUNT" required />
        </div>
        <template v-if="habit.previous.length">
          <div v-if="counted" class="grid gap-1">
            <h3 class="font-medium">{{ t('takeHistory') }}</h3>
            <p class="text-sm text-muted-foreground">{{ t('takeHistoryText') }}</p>
          </div>
          <Button
            v-for="p in habit.previous"
            :key="p.id"
            type="button"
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
          <Button type="button" variant="ghost" :disabled="busy" @click="choose()">{{ t('startFresh') }}</Button>
        </template>
        <DialogFooter v-else
          ><Button type="submit" :disabled="busy">{{ t('join') }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
</template>
