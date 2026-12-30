<script setup lang="ts">
import { computed, ref, watch } from 'vue'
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
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { api, ApiError } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import type { Challenge, Habit } from '@/lib/types'
import { addDays, daysIn } from './challenge'

/** Edits `challenge`, or creates one about one of the habits. */
const props = defineProps<{
  groupId: number
  habits: Habit[]
  challenge?: Challenge
  /** A prop, because an emit is lost once the dialog is gone. Works with @changed. */
  onChanged: () => unknown
}>()
const open = defineModel<boolean>('open', { required: true })

const form = ref({ habit: '', kind: 'together' as Challenge['kind'], name: '', from: '', until: '' })
const target = ref<number | ''>('') // empty while nothing is typed
const habit = computed(() => props.habits.find((h) => String(h.id) === form.value.habit))
const quit = computed(() => habit.value?.rule.kind === 'quit')
const kind = computed(() => (quit.value ? 'everyone' : form.value.kind)) // relapses are nothing to add up
const started = computed(() => !!props.challenge && props.challenge.from <= today.value)
const length = computed(() => daysIn(form.value.from, form.value.until) || 0)

// The same limits as on the server. The first day of a running one can be longer ago.
const earliest = computed(() => [addDays(today.value, -31)!, props.challenge?.from ?? '9999'].sort()[0])
const latest = computed(() => addDays(today.value, 2 * 366))

let opening = 0 // so that a late answer does not close the dialog after it was opened again
watch(open, () => {
  opening++
  const c = props.challenge
  form.value = {
    habit: String(c?.habit_id ?? props.habits[0]?.id ?? ''),
    kind: c?.kind ?? 'together',
    name: c?.name ?? '',
    from: c?.from ?? today.value,
    until: c?.until ?? addDays(today.value, 29)!,
  }
  target.value = c?.target ?? ''
})

const [busy, save] = useBusy(async () => {
  const current = opening
  const { name, from, until } = form.value
  const body = { habit_id: Number(form.value.habit), kind: kind.value, name, from, until, target: target.value }
  const path = `/groups/${props.groupId}/challenges`
  try {
    if (props.challenge) await api('PUT', `${path}/${props.challenge.id}`, body)
    else await api('POST', path, body)
  } catch (error) {
    // It or its habit was deleted in the meantime: show what is left.
    if (error instanceof ApiError && error.message === 'not_found') props.onChanged()
    throw error
  }
  if (current === opening) open.value = false
  props.onChanged()
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[90dvh] grid-cols-[minmax(0,1fr)] overflow-y-auto sm:max-w-md">
      <form class="grid grid-cols-[minmax(0,1fr)] gap-5" @submit.prevent="save">
        <DialogHeader>
          <DialogTitle>{{ t(challenge ? 'editChallenge' : 'newChallenge') }}</DialogTitle>
          <DialogDescription class="wrap-anywhere" :class="!started && 'sr-only'">{{
            started ? `${habit?.name}: ${t(kind === 'together' ? 'sharedGoal' : 'challenge')}` : t('challengesText')
          }}</DialogDescription>
        </DialogHeader>
        <template v-if="!started">
          <div class="grid grid-cols-[minmax(0,1fr)] gap-2">
            <Label for="challenge-habit">{{ t('challengeHabit') }}</Label>
            <Select v-model="form.habit">
              <SelectTrigger id="challenge-habit" class="w-full *:data-[slot=select-value]:min-w-0"
                ><SelectValue
              /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="h in habits" :key="h.id" :value="String(h.id)"
                  >{{ h.emoji }} {{ h.name }}</SelectItem
                >
              </SelectContent>
            </Select>
          </div>
          <div class="grid gap-2">
            <ToggleGroup
              type="single"
              variant="outline"
              class="w-full"
              :aria-label="t('challengeKind')"
              aria-describedby="challenge-kind-hint"
              :model-value="kind"
              @update:model-value="form.kind = ($event as Challenge['kind']) || form.kind"
            >
              <ToggleGroupItem
                v-for="k in ['together', 'everyone'] as const"
                :key="k"
                :value="k"
                :disabled="quit && k === 'together'"
                class="flex-1 data-[state=on]:bg-primary! data-[state=on]:text-primary-foreground!"
                >{{ t(k) }}</ToggleGroupItem
              >
            </ToggleGroup>
            <p id="challenge-kind-hint" class="text-xs text-muted-foreground">
              {{ t(quit ? 'everyoneQuitHint' : kind === 'together' ? 'togetherHint' : 'everyoneHint') }}
            </p>
          </div>
        </template>
        <div class="grid gap-2">
          <Label for="challenge-name"
            >{{ t('name') }} <span class="font-normal text-muted-foreground">({{ t('optional') }})</span></Label
          >
          <Input id="challenge-name" v-model="form.name" maxlength="60" :placeholder="habit?.name" />
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <div class="grid gap-2">
            <Label for="challenge-from">{{ t('breakFrom') }}</Label>
            <Input id="challenge-from" v-model="form.from" type="date" required :min="earliest" :max="latest" />
          </div>
          <div class="grid gap-2">
            <Label for="challenge-until">{{ t('breakUntil') }}</Label>
            <Input
              id="challenge-until"
              v-model="form.until"
              type="date"
              required
              :min="form.from > today ? form.from : today"
              :max="addDays(form.from, 365)"
            />
          </div>
        </div>
        <div class="grid gap-2">
          <Label for="challenge-target">{{
            kind === 'everyone'
              ? t('daysPerPerson')
              : habit?.unit
                ? `${t('goalTarget')} (${habit.unit})`
                : t('goalTarget')
          }}</Label>
          <Input
            id="challenge-target"
            v-model.number="target"
            type="number"
            min="1"
            :max="kind === 'everyone' ? Math.max(1, length) : 1_000_000_000"
            required
            aria-describedby="challenge-target-hint"
          />
          <p id="challenge-target-hint" class="text-xs text-muted-foreground">
            {{ kind === 'everyone' ? t('daysPerPersonHint', Math.max(0, length)) : t('goalTargetHint') }}
          </p>
        </div>
        <DialogFooter>
          <Button type="submit" :disabled="busy">{{ t(challenge ? 'save' : 'create') }}</Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
