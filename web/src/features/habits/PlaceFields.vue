<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { api } from '@/lib/api'
import { t } from '@/lib/i18n'
import type { Place, Progress } from '@/lib/types'
import { categoriesOf, timesOfDay, timeText } from './format'

/** Habits to `quit` have their own part of the Today page, whatever the time of day. */
defineProps<{ quit?: boolean }>()
const place = defineModel<Place>({ required: true })
const known = ref<string[]>([])

onMounted(async () => {
  try {
    known.value = categoriesOf(await api<Progress[]>('GET', '/habits'))
  } catch (error) {
    console.error(error) // only the suggestions are missing
  }
})
</script>

<template>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-2">
    <div class="grid grid-cols-[minmax(0,1fr)] gap-5 sm:gap-3" :class="!quit && 'sm:grid-cols-2'">
      <div v-if="!quit" class="grid grid-cols-[minmax(0,1fr)] gap-2">
        <Label for="time-of-day">{{ t('timeOfDay') }}</Label>
        <!-- An item of the list cannot have an empty value. -->
        <Select
          :model-value="place.time_of_day || 'any'"
          @update:model-value="place.time_of_day = $event === 'any' ? '' : ($event as Place['time_of_day'])"
        >
          <SelectTrigger id="time-of-day" class="w-full"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem v-for="time in timesOfDay" :key="time" :value="time || 'any'">{{ timeText(time) }}</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div class="grid grid-cols-[minmax(0,1fr)] gap-2">
        <Label for="category"
          >{{ t('category') }} <span class="font-normal text-muted-foreground">({{ t('optional') }})</span></Label
        >
        <Input
          id="category"
          v-model="place.category"
          maxlength="30"
          list="categories"
          autocomplete="off"
          aria-describedby="place-hint"
        />
        <datalist id="categories">
          <option v-for="c in known" :key="c" :value="c" />
        </datalist>
      </div>
    </div>
    <p id="place-hint" class="text-xs text-muted-foreground">{{ t('placeHint') }}</p>
  </div>
</template>
