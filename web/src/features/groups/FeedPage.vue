<script setup lang="ts">
import { onMounted, ref } from 'vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import type { FeedItem } from '@/lib/types'
import FeedCard from './FeedCard.vue'
import NewsList from './NewsList.vue'

const items = ref<FeedItem[]>()
const more = ref(false)

const [loading, load] = useBusy(async () => {
  const shown = items.value ?? []
  const page = await api<{ items: FeedItem[]; more: boolean }>('GET', `/feed?before=${shown.at(-1)?.photo_id ?? 0}`)
  items.value = [...shown, ...page.items]
  more.value = page.more
})
onMounted(load)
</script>

<template>
  <PageHeader :title="t('feed')" :subtitle="t('feedText')" />
  <div class="grid max-w-2xl grid-cols-[minmax(0,1fr)] gap-6">
    <NewsList />
    <EmptyState v-if="items && !items.length" :title="t('noFeed')" :text="t('noFeedText')" />
    <template v-for="(item, i) in items" :key="item.photo_id">
      <FeedCard v-if="item.photo" v-model:item="items![i]!" />
    </template>
    <Button v-if="more" variant="outline" class="justify-self-center" :disabled="loading" @click="load">{{
      t('loadMore')
    }}</Button>
  </div>
</template>
