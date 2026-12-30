<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api } from '@/lib/api'
import { session } from '@/lib/session'
import type { Entry } from '@/lib/types'
import CommentList from './CommentList.vue'
import EntryPhoto from './EntryPhoto.vue'
import ReactionBar from './ReactionBar.vue'

// Everything attached to an entry, which must exist.
const props = defineProps<{
  habitId: number
  userId: number
  day: string
  archived: boolean
  /** A prop, because an emit is lost if the dialog closes while the request runs. Works with @changed. */
  onChanged: () => unknown
}>()
const path = computed(() => `/habits/${props.habitId}/entries/${props.userId}/${props.day}`)
const entry = ref<Entry>()

async function load() {
  const requested = path.value
  const result = await api<Entry>('GET', requested)
  if (requested === path.value) entry.value = result
}
function changed() {
  props.onChanged()
  return load()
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
  <div v-if="entry" class="grid grid-cols-[minmax(0,1fr)] gap-3">
    <EntryPhoto
      :path="path"
      :photo="entry.photo"
      :mine="userId === session.user?.id"
      :archived="archived"
      @changed="changed"
    />
    <ReactionBar :path="path" :reactions="entry.reactions" :archived="archived" @changed="changed" />
    <ul v-if="entry.reactions.length" class="text-sm text-muted-foreground">
      <li v-for="r in entry.reactions" :key="r.user.id + r.emoji">{{ r.emoji }} {{ r.user.username }}</li>
    </ul>
    <CommentList :path="path" :comments="entry.comments" :owner-id="userId" :archived="archived" @changed="changed" />
  </div>
</template>
