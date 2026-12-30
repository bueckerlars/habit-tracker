<script setup lang="ts">
import { useEventListener } from '@vueuse/core'
import { nextTick, onMounted, ref, useTemplateRef } from 'vue'
import { useRoute } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Entry, FeedItem, Progress } from '@/lib/types'
import FeedCard from './FeedCard.vue'

const items = ref<FeedItem[]>()
const more = ref(false)

const [loading, load] = useBusy(async () => {
  const shown = items.value ?? []
  const page = await api<{ items: FeedItem[]; more: boolean }>('GET', `/feed?before=${shown.at(-1)?.photo_id ?? 0}`)
  items.value = [...shown, ...page.items]
  more.value = page.more
})

// A notification leads to one of my own posts, as `?post=<habit>/<day>`.
const MAX_PAGES = 10
const [, habitId, day] = /^(\d+)\/(\d{4}-\d{2}-\d{2})$/.exec(String(useRoute().query.post)) ?? []
const isWanted = (i: FeedItem) => i.user.id === session.user?.id && String(i.habit.id) === habitId && i.day === day
/** The post if it is not part of the feed, because it has no photo or is no longer shared. */
const extra = ref<FeedItem>()

onMounted(async () => {
  await load()
  if (!habitId || !day) return
  const user = session.user!
  const entry = await api<Entry>('GET', `/habits/${habitId}/entries/${user.id}/${day}`)
  const found = () => items.value!.some(isWanted)
  if (entry.photo) for (let page = 1; page < MAX_PAGES && more.value && !found(); page++) await load()
  if (!found()) {
    const habit = await api<Progress>('GET', `/habits/${habitId}`)
    extra.value = { ...entry, photo_id: 0, day, user, habit }
  }
  await nextTick()
  following = true
  follow()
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
      <EmptyState v-else-if="items && !items.length" :title="t('noFeed')" :text="t('noFeedText')" />
      <template v-for="(item, i) in items" :key="item.photo_id">
        <FeedCard v-if="item.photo" v-model:item="items![i]!" :wanted="isWanted(item)" />
      </template>
      <Button v-if="more" variant="outline" class="justify-self-center" :disabled="loading" @click="load">{{
        t('loadMore')
      }}</Button>
    </div>
  </div>
</template>
