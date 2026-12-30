<script setup lang="ts">
import { useEventListener } from '@vueuse/core'
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import UserAvatar from '@/components/UserAvatar.vue'
import { Button } from '@/components/ui/button'
import { formatDay, t } from '@/lib/i18n'
import { readNews } from '@/lib/news'
import type { News } from '@/lib/types'

const news = ref<News[]>([])
const all = ref(false)
// Everything unseen, or a few to remember.
const shown = computed(() => (all.value ? news.value : news.value.filter((n, i) => n.unseen || i < 3)))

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
        <RouterLink
          :to="{ path: `/habits/${n.habit.id}`, query: { day: n.day } }"
          class="-mx-2 flex items-center gap-3 rounded-lg p-2 text-sm outline-none hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring"
        >
          <UserAvatar :user="n.user" />
          <span class="min-w-0 flex-1">
            <span class="block truncate"
              ><b class="font-medium">{{ n.user.username }}</b> {{ n.reaction || n.comment }}</span
            >
            <span class="block truncate text-xs text-muted-foreground"
              >{{ n.habit.emoji }} {{ n.habit.name }}, {{ formatDay(n.day, { day: 'numeric', month: 'short' }) }}</span
            >
          </span>
          <span v-if="n.unseen" class="size-2 shrink-0 rounded-full bg-primary" role="img" :aria-label="t('new')" />
        </RouterLink>
      </li>
    </ul>
    <Button v-if="shown.length < news.length" variant="ghost" class="justify-self-start" @click="all = true">{{
      t('showAll')
    }}</Button>
  </section>
</template>
