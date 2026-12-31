<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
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
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { amountText, t } from '@/lib/i18n'
import type { Habit } from '@/lib/types'
import { MAX_AMOUNTS, MAX_COUNT } from './format'

/** What I change about a group habit only for myself. Empty fields stand for the values of the group. */
const props = defineProps<{
  habit: Habit
  /** A prop, because an emit is lost once the dialog is gone. Works with @changed. */
  onChanged: () => unknown
}>()
const open = defineModel<boolean>('open', { required: true })
const target = ref<number | ''>('')
const amounts = ref<(number | '')[]>([]) // the step first
const group = computed(
  () =>
    props.habit.defaults ?? { target: props.habit.rule.target, step: props.habit.step, amounts: props.habit.amounts },
)
const groupAmounts = computed(() => [group.value.step, ...(props.habit.unit ? group.value.amounts : [])])

let opening = 0 // so that a late answer does not close the dialog after it was opened again
watch(open, () => {
  opening++
  const own = props.habit.own
  target.value = own?.target || ''
  amounts.value = Array.from(
    { length: props.habit.unit ? 1 + MAX_AMOUNTS : 1 },
    (_, i) => (own?.step ? [own.step, ...own.amounts][i] : '') ?? '',
  )
})
const [busy, save] = useBusy(async () => {
  const current = opening
  const [step, ...more] = amounts.value
  await api('PUT', `/habits/${props.habit.id}/own`, {
    target: target.value || 0,
    step: step || 0,
    amounts: more.filter(Boolean),
  })
  if (current === opening) open.value = false
  toast.success(t('saved'))
  props.onChanged()
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[90dvh] grid-cols-[minmax(0,1fr)] overflow-y-auto">
      <form class="grid grid-cols-[minmax(0,1fr)] gap-4" @submit.prevent="save">
        <DialogHeader>
          <DialogTitle class="wrap-break-word">{{ habit.emoji }} {{ habit.name }}</DialogTitle>
          <DialogDescription>{{ t('ownText') }}</DialogDescription>
        </DialogHeader>
        <div class="grid justify-items-start gap-2">
          <Label for="own-target">{{ t('target') }}{{ habit.unit && ` (${habit.unit})` }}</Label>
          <Input
            id="own-target"
            v-model.number="target"
            type="number"
            min="1"
            :max="MAX_COUNT"
            :placeholder="String(group.target)"
            aria-describedby="group-target"
          />
          <p id="group-target" class="text-xs text-muted-foreground">
            {{ t('ofGroup', amountText(group.target, habit.unit)) }}
          </p>
          <Button v-if="target !== ''" type="button" variant="outline" size="sm" @click="target = ''">{{
            t('useGroupTarget')
          }}</Button>
        </div>
        <div role="group" aria-labelledby="own-amounts" class="grid justify-items-start gap-2">
          <span id="own-amounts" class="text-sm leading-none font-medium">{{
            t(habit.unit ? 'amounts' : 'step')
          }}</span>
          <div class="grid w-full grid-cols-4 gap-x-3">
            <Input
              v-for="(_, i) in amounts"
              :key="i"
              v-model.number="amounts[i]"
              :aria-label="habit.unit ? t('amount', i + 1) : t('step')"
              type="number"
              min="1"
              :max="MAX_COUNT"
              :placeholder="amounts.some(Boolean) ? '' : String(groupAmounts[i] ?? '')"
              :required="i === 0 && amounts.some(Boolean)"
            />
          </div>
          <p class="text-xs text-muted-foreground">
            {{ t('ofGroup', groupAmounts.map((n) => amountText(n, habit.unit)).join(', ')) }}
          </p>
          <Button
            v-if="amounts.some(Boolean)"
            type="button"
            variant="outline"
            size="sm"
            @click="amounts = amounts.map(() => '')"
            >{{ t(habit.unit ? 'useGroupAmounts' : 'useGroupStep') }}</Button
          >
        </div>
        <DialogFooter
          ><Button type="submit" :disabled="busy">{{ t('save') }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
</template>
