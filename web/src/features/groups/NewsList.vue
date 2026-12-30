<script setup lang="ts">
import { useEventListener } from '@vueuse/core'
import { computed, onMounted, ref } from 'vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { today } from '@/lib/clock'
import { relativeDay, t } from '@/lib/i18n'
import { readNews } from '@/lib/news'
import { session } from '@/lib/session'
import type { Entry, FeedItem, News } from '@/lib/types'
import FeedCard from './FeedCard.vue'

const emit = defineEmits<{ changed: [post: FeedItem] }>()

const news = ref<News[]>([])
const all = ref(false)
// Everything unseen, or a few to remember.
const shown = computed(() => (all.value ? news.value : news.value.filter((n, i) => n.unseen || i < 3)))

// The entry a news item is about opens below it, so that one can answer right away.
const key = (n: News) => JSON.stringify([n.user.id, n.habit.id, n.day, n.reaction, n.comment])
const opened = ref('')
const post = ref<FeedItem>()
async function toggle(n: News) {
  post.value = undefined
  if (opened.value === key(n)) {
    opened.value = ''
    return
  }
  const wanted = (opened.value = key(n))
  const user = session.user!
  const entry = await api<Entry>('GET', `/habits/${n.habit.id}/entries/${user.id}/${n.day}`)
  if (opened.value === wanted) post.value = { ...entry, photo_id: 0, day: n.day, user, habit: n.habit }
}
function update(value: FeedItem) {
  post.value = value
  emit('changed', value)
}

async function load() {
  // Reading marks everything as seen, but what was new stays marked while the page is open.
  const marked = new Set(news.value.filter((n) => n.unseen).map((n) => JSON.stringify(n)))
  const latest = await readNews()
  news.value = latest.map((n) => ({ ...n, unseen: n.unseen || marked.has(JSON.stringify({ ...n, unseen: true })) }))
}
onMounted(load)
useEventListener(document, 'visibilitychange', () => {
  if (!document.hidden) return load()
})
</script>

<template>
  <section v-if="news.length" :aria-label="t('news')" class="grid grid-cols-[minmax(0,1fr)] gap-2">
    <h2 class="text-lg font-semibold">{{ t('news') }}</h2>
    <ul class="grid grid-cols-[minmax(0,1fr)]">
      <li v-for="(n, i) in shown" :key="i">
        <button
          type="button"
          class="-mx-2 flex w-[calc(100%+1rem)] items-center gap-3 rounded-lg p-2 text-left text-sm outline-none hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring"
          :aria-expanded="opened === key(n)"
          @click="toggle(n)"
        >
          <UserAvatar :user="n.user" />
          <span class="min-w-0 flex-1">
            <span class="block truncate"
              ><b class="font-medium">{{ n.user.username }}</b>
              {{ n.reaction ? t('newsReaction', n.reaction) : t('newsComment', n.comment) }}</span
            >
            <span class="block truncate text-xs text-muted-foreground"
              >{{ n.habit.emoji }} {{ n.habit.name }}, {{ relativeDay(n.day, today) }}</span
            >
          </span>
          <span v-if="n.unseen" class="size-2 shrink-0 rounded-full bg-primary" role="img" :aria-label="t('new')" />
        </button>
        <FeedCard v-if="post && opened === key(n)" class="mt-1 mb-3" :item="post" @update:item="update" />
      </li>
    </ul>
    <Button v-if="shown.length < news.length" variant="ghost" class="justify-self-start" @click="all = true">{{
      t('showAll')
    }}</Button>
  </section>
</template>
