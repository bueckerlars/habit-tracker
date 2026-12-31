<script setup lang="ts">
import { useEventListener } from '@vueuse/core'
import { nextTick, onMounted, ref, useTemplateRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { outdated } from '@/lib/changes'
import { t } from '@/lib/i18n'
import type { FeedItem } from '@/lib/types'
import FeedCard from './FeedCard.vue'

const items = ref<FeedItem[]>()
const more = ref(false)

const read = (before: number) => api<{ items: FeedItem[]; more: boolean }>('GET', `/feed?before=${before}`)
const [loading, load] = useBusy(async () => {
  const shown = items.value ?? []
  const page = await read(shown.at(-1)?.photo_id ?? 0)
  items.value = [...shown, ...page.items]
  more.value = page.more
})

// A notification leads to a post, as `?post=<habit>/<user>/<day>`.
const MAX_PAGES = 10
const wanted = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\/\d+\/\d{4}-\d{2}-\d{2}$/.exec(
  String(useRoute().query.post),
)?.[0]
const isWanted = (i: FeedItem) => `${i.habit.id}/${i.user.id}/${i.day}` === wanted
/** The post if it is not part of the feed, because it has no photo or is no longer shared. */
const extra = ref<FeedItem>()

const [failed, open] = useLoad(async () => {
  await load()
  if (!wanted) return
  const [habitId, userId, day] = wanted.split('/')
  const post = await api<FeedItem>('GET', `/habits/${habitId}/entries/${userId}/${day}`)
  const found = () => items.value!.some(isWanted)
  if (post.photo) for (let page = 1; page < MAX_PAGES && more.value && !found(); page++) await load()
  if (!found()) extra.value = post
  await nextTick()
  following = true
  follow()
})
onMounted(open)
watch(outdated, async () => {
  if (!items.value) return open() // it was opened without a connection
  const atTop = () => scrollY === 0 && !loading.value // elsewhere the posts being read would move away
  if (!atTop()) return
  const page = await read(0)
  if (!atTop()) return
  items.value = page.items
  more.value = page.more
})

// Photos above the post still load and push it away, so stay with it until the user moves.
const list = useTemplateRef('list')
let following = false
function follow() {
  if (following) list.value?.querySelector('[data-wanted]')?.scrollIntoView({ block: 'start' })
}
useEventListener(['wheel', 'touchstart', 'pointerdown', 'keydown'], () => (following = false), { passive: true })
</script>

<template>
  <div class="mx-auto max-w-lg">
    <PageHeader :title="t('feed')" :subtitle="t('feedText')" />
    <div ref="list" class="grid grid-cols-[minmax(0,1fr)] gap-6" @load.capture="follow">
      <FeedCard v-if="extra" v-model:item="extra" wanted />
      <PageSkeleton v-else-if="!items" :failed="failed" @retry="open" />
      <EmptyState v-else-if="!items.length" :title="t('noFeed')" :text="t('noFeedText')" />
      <template v-for="(item, i) in items" :key="item.photo_id">
        <FeedCard v-if="item.photo" v-model:item="items![i]!" :wanted="isWanted(item)" />
      </template>
      <Button v-if="more" variant="outline" class="justify-self-center" :disabled="loading" @click="load">{{
        t('loadMore')
      }}</Button>
    </div>
  </div>
</template>
