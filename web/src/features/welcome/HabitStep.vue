<script setup lang="ts">
import { Check, Plus } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import { Button } from '@/components/ui/button'
import HabitDialog from '@/features/habits/HabitDialog.vue'
import { scheduleText } from '@/features/habits/format'
import { type Template, templates } from '@/features/habits/templates'
import { api } from '@/lib/api'
import { t } from '@/lib/i18n'
import type { Progress } from '@/lib/types'

defineEmits<{ next: [] }>()
const habits = ref<Progress[]>([])
async function load() {
  habits.value = await api<Progress[]>('GET', '/habits')
}
onMounted(load)

const creating = ref(false)
const template = ref<Template>()
function create(from?: Template) {
  template.value = from
  creating.value = true
}
</script>

<template>
  <section v-if="habits.length" class="grid grid-cols-[minmax(0,1fr)] gap-2">
    <h2 class="text-sm font-medium">{{ t('addedHabits') }}</h2>
    <ul class="divide-y rounded-xl bg-card ring-1 ring-foreground/10">
      <li v-for="h in habits" :key="h.id" class="flex items-center gap-3 px-3 py-2.5 text-sm">
        <span aria-hidden="true" class="text-base">{{ h.emoji }}</span>
        <span class="min-w-0 flex-1 truncate">{{ h.name }}</span>
        <Check class="size-4 shrink-0 text-muted-foreground" />
      </li>
    </ul>
  </section>
  <div class="grid grid-cols-[repeat(2,minmax(0,1fr))] gap-2">
    <button
      v-for="h in templates"
      :key="h.emoji"
      type="button"
      class="flex items-center gap-2.5 rounded-xl bg-card p-3 text-left ring-1 ring-foreground/10 outline-none hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring"
      @click="create(h)"
    >
      <span aria-hidden="true" class="text-xl">{{ h.emoji }}</span>
      <span class="min-w-0">
        <span class="block text-sm font-medium wrap-break-word">{{ h.name }}</span>
        <span class="block text-xs text-muted-foreground">{{ scheduleText(h.rule) }}</span>
      </span>
    </button>
  </div>
  <div class="flex flex-wrap justify-between gap-2">
    <Button variant="outline" size="lg" @click="create()"><Plus /> {{ t('ownHabit') }}</Button>
    <Button :variant="habits.length ? 'default' : 'ghost'" size="lg" @click="$emit('next')">{{
      habits.length ? t('next') : t('skip')
    }}</Button>
  </div>
  <HabitDialog v-model:open="creating" :template="template" @saved="load" />
</template>
