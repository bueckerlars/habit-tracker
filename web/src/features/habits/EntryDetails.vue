<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api } from '@/lib/api'
import type { Entry } from '@/lib/types'
import ReactionBar from './ReactionBar.vue'

// Everything attached to an entry, which must exist.
const props = defineProps<{ habitId: number; userId: number; day: string; archived: boolean }>()
const path = computed(() => `/habits/${props.habitId}/entries/${props.userId}/${props.day}`)
const entry = ref<Entry>()

async function load() {
  const requested = path.value
  const result = await api<Entry>('GET', requested)
  if (requested === path.value) entry.value = result
}
watch(
  path,
  () => {
    entry.value = undefined
    return load()
  },
  { immediate: true },
)
</script>

<template>
  <div v-if="entry" class="grid gap-2">
    <ReactionBar :path="path" :reactions="entry.reactions" :archived="archived" @changed="load" />
    <ul v-if="entry.reactions.length" class="text-sm text-muted-foreground">
      <li v-for="r in entry.reactions" :key="r.user.id + r.emoji">{{ r.emoji }} {{ r.user.username }}</li>
    </ul>
  </div>
</template>
