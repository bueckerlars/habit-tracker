<script setup lang="ts">
import { ChevronDown } from '@lucide/vue'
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
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t, weekdayName } from '@/lib/i18n'
import type { Habit, Place, Rule } from '@/lib/types'
import { MAX_AMOUNTS, MAX_COUNT, placeOf, scheduleText } from './format'
import PlaceFields from './PlaceFields.vue'
import ReminderField from './ReminderField.vue'
import { type Template, templates } from './templates'

/** Edits `habit`, or creates one, in the group if given and starting from `template`. */
const props = defineProps<{ habit?: Habit; groupId?: number; template?: Template }>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ saved: [] }>()

const colors = ['green', 'teal', 'blue', 'purple', 'pink', 'red', 'orange', 'yellow']
// By theme: sport, health, food, learning and work, creative, home, nature, people and mood
const emojis = `
  💪 🏃 🚶 🚴 🏊 🧗 🤸 🏋️ ⚽ 🏀 🎾 🏓 🥊 ⛷️ 🥾 👟
  🧘 😴 🛏️ ⏰ 💊 🩺 🦷 🪥 🚿 🧴 🧠 🚭 📵
  💧 🥗 🍎 🥦 🥕 🍌 🥚 🍳 🥣 🍲 🍵 ☕ 🍬 🍔 🍺 🍷
  📚 📖 ✍️ 📝 🎓 🌍 💬 💻 📧 📅 ✅ 🎯 💼 💰 📈
  🎸 🎹 🎤 🎧 🎨 📷 🎮 🧩 ♟️ 🧶 🎬
  🧹 🧺 🧽 🍽️ 🗑️ ♻️ 🔧 🏠 🚗 🚌
  🌱 🪴 🌳 🌻 ☀️ 🌙 🐕 🐈 🐟
  ❤️ 👪 👶 🤝 📞 🙏 😊 🎉 ⭐ 🔥
`
  .trim()
  .split(/\s+/)

const form = ref({ name: '', description: '', emoji: '', color: '', unit: '', step: 1 })
const amounts = ref<(number | '')[]>([]) // empty where nothing is typed
const rule = ref<Rule>({ kind: 'daily', weekdays: 0, times: 0, target: 1 })
const reminder = ref('')
const place = ref<Place>(placeOf())
const quit = computed(() => rule.value.kind === 'quit')

function fill(h?: Template, description = '') {
  form.value = {
    name: h?.name ?? '',
    description,
    emoji: h?.emoji ?? '💪',
    color: h?.color ?? 'green',
    unit: h?.unit ?? '',
    step: h?.step ?? 1,
  }
  amounts.value = Array.from({ length: MAX_AMOUNTS }, (_, i) => h?.amounts?.[i] ?? '')
  rule.value = {
    kind: h?.rule.kind ?? 'daily',
    weekdays: h?.rule.weekdays || 0b11111,
    times: h?.rule.times || 3,
    target: h?.rule.target ?? 1,
  }
}
let opening = 0 // so that a late answer does not close the dialog after it was opened again
watch(
  open,
  () => {
    opening++
    const h = props.habit
    // Those for everyone, not my own ones.
    const values = h?.defaults ?? (h && { target: h.rule.target, step: h.step, amounts: h.amounts })
    fill(h && values ? { ...h, ...values, rule: { ...h.rule, target: values.target } } : props.template, h?.description)
    reminder.value = props.habit?.reminder ?? ''
    place.value = placeOf(props.habit)
  },
  { immediate: true },
)

const [busy, save] = useBusy(async () => {
  // All of it now, because closing the dialog resets the form while the requests still run.
  const current = opening
  const wanted = { reminder: quit.value ? '' : reminder.value, place: { ...place.value } }
  // Fields that are hidden may have been left empty.
  const body = {
    ...form.value,
    step: form.value.step || 1,
    amounts: form.value.unit.trim() ? amounts.value.filter(Boolean) : [],
    rule: { ...rule.value, times: rule.value.times || 0, target: quit.value ? 1 : rule.value.target },
  }
  let habit = props.habit
  if (habit) await api('PUT', `/habits/${habit.id}`, body)
  else habit = await api<Habit>('POST', props.groupId ? `/groups/${props.groupId}/habits` : '/habits', body)
  try {
    if (wanted.reminder !== habit.reminder) await api('PUT', `/habits/${habit.id}/reminder`, { time: wanted.reminder })
  } catch (error) {
    console.error(error)
    toast.error(t('reminderNotSaved', habit.name))
  }
  try {
    const { time_of_day, category } = wanted.place
    if (time_of_day !== habit.time_of_day || category !== habit.category)
      await api('PUT', `/habits/${habit.id}/place`, wanted.place)
  } catch (error) {
    console.error(error)
    toast.error(t('placeNotSaved', habit.name))
  }
  if (current === opening) open.value = false // also without those two, because saving again would create a second habit
  emit('saved')
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-md">
      <form class="grid gap-5" @submit.prevent="save">
        <DialogHeader>
          <DialogTitle>{{ habit ? t('editHabit') : t('newHabit') }}</DialogTitle>
          <DialogDescription :class="(!habit || quit) && 'sr-only'">{{
            habit && !quit ? t('ruleHint') : t('schedule')
          }}</DialogDescription>
        </DialogHeader>
        <DropdownMenu v-if="!habit">
          <DropdownMenuTrigger as-child>
            <Button type="button" variant="outline" class="justify-between"
              >{{ t('useTemplate') }} <ChevronDown class="text-muted-foreground"
            /></Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent>
            <DropdownMenuItem v-for="h in templates" :key="h.emoji" @select="fill(h, form.description)">
              <span aria-hidden="true">{{ h.emoji }}</span>
              <span class="min-w-0 flex-1 truncate">{{ h.name }}</span>
              <span class="text-xs text-muted-foreground">{{ scheduleText(h.rule) }}</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
        <div class="grid grid-cols-[1fr_4.5rem] gap-3">
          <div class="grid gap-2">
            <Label for="name">{{ t('name') }}</Label>
            <Input id="name" v-model="form.name" required maxlength="60" />
          </div>
          <div class="grid gap-2">
            <Label for="emoji">{{ t('emoji') }}</Label>
            <Input id="emoji" v-model="form.emoji" required maxlength="16" class="text-center" />
          </div>
          <div
            role="radiogroup"
            :aria-label="t('emoji')"
            class="col-span-2 grid max-h-36 grid-cols-[repeat(auto-fill,minmax(2.25rem,1fr))] gap-1 overflow-y-auto rounded-lg border p-1"
          >
            <label v-for="e in emojis" :key="e" class="relative cursor-pointer">
              <input v-model="form.emoji" type="radio" name="emoji" :value="e" :aria-label="e" class="peer sr-only" />
              <span
                class="grid h-9 place-items-center rounded-md text-lg peer-checked:bg-muted peer-focus-visible:ring-3 peer-focus-visible:ring-ring hover:bg-muted"
                >{{ e }}</span
              >
            </label>
          </div>
        </div>
        <div class="grid gap-2">
          <Label for="description"
            >{{ t('description') }} <span class="font-normal text-muted-foreground">({{ t('optional') }})</span></Label
          >
          <Textarea id="description" v-model="form.description" maxlength="500" rows="2" />
        </div>
        <fieldset class="grid gap-2">
          <legend class="mb-2 text-sm font-medium">{{ t('color') }}</legend>
          <div class="flex flex-wrap gap-2.5">
            <label v-for="c in colors" :key="c" class="cursor-pointer" :class="`habit-${c}`">
              <input v-model="form.color" type="radio" name="color" :value="c" :aria-label="c" class="peer sr-only" />
              <span
                class="block size-7 rounded-full bg-(--habit) ring-offset-2 ring-offset-popover peer-checked:ring-2 peer-checked:ring-foreground peer-focus-visible:ring-3 peer-focus-visible:ring-ring"
              />
            </label>
          </div>
        </fieldset>
        <div v-if="!habit || !quit" class="grid gap-2">
          <Label for="schedule">{{ t('schedule') }}</Label>
          <Select v-model="rule.kind">
            <SelectTrigger id="schedule" class="w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="k in ['daily', 'weekdays', 'weekly'] as const" :key="k" :value="k">{{
                t(k)
              }}</SelectItem>
              <SelectItem v-if="!habit" value="quit">{{ t('quit') }}</SelectItem>
            </SelectContent>
          </Select>
          <ToggleGroup
            v-if="rule.kind === 'weekdays'"
            type="multiple"
            variant="outline"
            class="w-full"
            :aria-label="t('weekdays')"
            :model-value="[0, 1, 2, 3, 4, 5, 6].filter((i) => (rule.weekdays >> i) & 1).map(String)"
            @update:model-value="rule.weekdays = ($event as string[]).reduce((sum, i) => sum | (1 << Number(i)), 0)"
          >
            <ToggleGroupItem
              v-for="i in 7"
              :key="i"
              :value="String(i - 1)"
              class="min-w-0 flex-1 px-0 data-[state=on]:bg-primary! data-[state=on]:text-primary-foreground!"
              >{{ weekdayName(i - 1) }}</ToggleGroupItem
            >
          </ToggleGroup>
          <template v-if="rule.kind === 'weekly'">
            <Label for="times" class="mt-1">{{ t('timesPerWeek') }}</Label>
            <Input id="times" v-model.number="rule.times" type="number" min="1" max="7" required />
          </template>
        </div>
        <p v-if="quit" class="text-xs text-muted-foreground">
          {{ t('quitHint') }}
          <template v-if="!groupId && !habit?.group_id">{{ t('quitEarlier') }}</template>
        </p>
        <div v-else class="grid gap-2">
          <div class="grid grid-cols-3 items-end gap-x-3 gap-y-2">
            <Label for="target">{{ t('target') }}</Label>
            <Label for="unit">{{ t('unit') }}</Label>
            <Label v-if="!form.unit.trim()" for="step">{{ t('step') }}</Label>
            <span v-else />
            <Input id="target" v-model.number="rule.target" type="number" min="1" :max="MAX_COUNT" required />
            <Input id="unit" v-model="form.unit" maxlength="12" autocapitalize="none" />
            <Input
              v-if="!form.unit.trim()"
              id="step"
              v-model.number="form.step"
              type="number"
              min="1"
              :max="MAX_COUNT"
              required
            />
          </div>
          <div v-if="form.unit.trim()" role="group" aria-labelledby="amounts" class="mt-1 grid gap-2">
            <span id="amounts" class="text-sm leading-none font-medium">{{ t('amounts') }}</span>
            <div class="grid grid-cols-4 gap-x-3">
              <Input
                v-model.number="form.step"
                :aria-label="t('amount', 1)"
                type="number"
                min="1"
                :max="MAX_COUNT"
                required
              />
              <Input
                v-for="(_, i) in amounts"
                :key="i"
                v-model.number="amounts[i]"
                :aria-label="t('amount', i + 2)"
                type="number"
                min="1"
                :max="MAX_COUNT"
              />
            </div>
          </div>
          <p class="text-xs text-muted-foreground">{{ t('targetHint') }}</p>
          <p v-if="habit?.some_own" class="text-xs" aria-live="polite">
            {{ t(form.unit.trim() === habit.unit ? 'someOwn' : 'someOwnUnit') }}
          </p>
        </div>
        <PlaceFields v-if="!habit || habit.joined" v-model="place" :quit="quit" />
        <ReminderField v-if="!quit && (!habit || habit.joined)" v-model="reminder" />
        <DialogFooter>
          <Button type="submit" :disabled="busy || (rule.kind === 'weekdays' && !rule.weekdays)">{{
            habit ? t('save') : t('create')
          }}</Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
