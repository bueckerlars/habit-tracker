<script setup lang="ts">
import { MessageCircle } from '@lucide/vue'
import { ref } from 'vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import CommentList from '@/features/habits/CommentList.vue'
import ReactionBar from '@/features/habits/ReactionBar.vue'
import { api } from '@/lib/api'
import { formatDay, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Entry, FeedItem } from '@/lib/types'

const item = defineModel<FeedItem>('item', { required: true })
const path = `/habits/${item.value.habit.id}/entries/${item.value.user.id}/${item.value.day}`
const commenting = ref(false)

async function reload() {
  item.value = { ...item.value, ...(await api<Entry>('GET', path)) }
}
</script>

<template>
  <Card>
    <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-3">
      <div class="flex items-center gap-3">
        <UserAvatar :user="item.user" />
        <div class="min-w-0 flex-1">
          <h2 class="truncate font-medium">
            {{ item.user.username }}
            <span v-if="item.user.id === session.user?.id" class="font-normal text-muted-foreground"
              >({{ t('you') }})</span
            >
          </h2>
          <p class="truncate text-sm text-muted-foreground">{{ item.habit.emoji }} {{ item.habit.name }}</p>
        </div>
        <time :datetime="item.day" class="shrink-0 text-xs text-muted-foreground">{{
          formatDay(item.day, { day: 'numeric', month: 'short', year: 'numeric' })
        }}</time>
      </div>
      <a
        :href="item.photo"
        target="_blank"
        class="rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
      >
        <img
          :src="item.photo"
          :alt="`${item.user.username}, ${item.habit.name}: ${t('photo')}`"
          loading="lazy"
          class="max-h-128 min-h-40 w-full rounded-lg bg-muted object-contain"
        />
      </a>
      <div class="flex flex-wrap items-center gap-1.5">
        <ReactionBar :path="path" :reactions="item.reactions" :archived="item.habit.archived" @changed="reload" />
        <Button
          variant="ghost"
          size="lg"
          class="rounded-full"
          :aria-expanded="commenting"
          :aria-label="`${item.user.username}: ${t('comments')} (${item.comments.length})`"
          @click="commenting = !commenting"
          ><MessageCircle /> {{ item.comments.length || '' }}</Button
        >
      </div>
      <CommentList
        v-if="commenting"
        :path="path"
        :comments="item.comments"
        :owner-id="item.user.id"
        :archived="item.habit.archived"
        @changed="reload"
      />
    </CardContent>
  </Card>
</template>
