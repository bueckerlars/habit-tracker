<script setup lang="ts">
import { useEventListener } from '@vueuse/core'
import { ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { useLoad } from '@/lib/busy'
import { outdated } from '@/lib/changes'
import { localDay, today } from '@/lib/clock'
import { locale, relativeDay, t } from '@/lib/i18n'
import { readNews } from '@/lib/news'
import { session } from '@/lib/session'
import type { News } from '@/lib/types'

const news = ref<News[]>()
const TEXTS = { reaction: 'newsReaction', comment: 'newsComment', reply: 'newsReply', like: 'newsLike' } as const

const time = (n: News) => {
  const at = new Date(n.created_at * 1000)
  return `${relativeDay(localDay(at), today.value)}, ${at.toLocaleTimeString(locale.value, { timeStyle: 'short' })}`
}

const [failed, load] = useLoad(async () => {
  // Reading marks everything as seen, but what was new stays marked while the page is open.
  const marked = new Set(news.value?.filter((n) => n.unseen).map((n) => JSON.stringify(n)))
  const latest = await readNews()
  news.value = latest.map((n) => ({ ...n, unseen: n.unseen || marked.has(JSON.stringify({ ...n, unseen: true })) }))
})
watch(outdated, load, { immediate: true })
useEventListener(document, 'visibilitychange', () => {
  if (!document.hidden) return load()
})
</script>

<template>
  <div class="mx-auto max-w-lg">
    <PageHeader :title="t('news')" />
    <PageSkeleton v-if="!news" :failed="failed" @retry="load" />
    <EmptyState v-else-if="!news.length" :title="t('noNews')" :text="t('noNewsText')" />
    <ul class="grid grid-cols-[minmax(0,1fr)]">
      <li v-for="(n, i) in news" :key="i">
        <RouterLink
          :to="n.kind === 'nudge' ? '/' : { path: '/feed', query: { post: `${n.habit.id}/${n.owner.id}/${n.day}` } }"
          class="-mx-2 flex items-center gap-3 rounded-lg p-2 text-sm outline-none hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring"
        >
          <UserAvatar :user="n.user" />
          <span class="min-w-0 flex-1">
            <span class="block truncate"
              ><b class="font-medium">{{ n.user.username }}</b>
              {{ n.kind === 'nudge' ? t('newsNudge') : t(TEXTS[n.kind], n.text) }}</span
            >
            <span v-if="n.kind === 'nudge'" class="block truncate text-xs text-muted-foreground">{{ time(n) }}</span>
            <span v-else class="block truncate text-xs text-muted-foreground"
              >{{ n.habit.emoji }} {{ n.habit.name
              }}{{ n.owner.id === session.user?.id ? '' : ` (${n.owner.username})` }},
              {{ relativeDay(n.day, today) }}</span
            >
          </span>
          <span v-if="n.unseen" class="size-2 shrink-0 rounded-full bg-primary" role="img" :aria-label="t('new')" />
        </RouterLink>
      </li>
    </ul>
  </div>
</template>
