<script setup lang="ts">
import { Heart, MessageCircle } from '@lucide/vue'
import { computed, nextTick, ref, useTemplateRef } from 'vue'
import { RouterLink } from 'vue-router'
import UserAvatar from '@/components/UserAvatar.vue'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import CommentList from '@/features/habits/CommentList.vue'
import ReactionBar from '@/features/habits/ReactionBar.vue'
import { api } from '@/lib/api'
import { today } from '@/lib/clock'
import { relativeDay, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { FeedItem } from '@/lib/types'

/** `wanted` is the post a notification leads to. */
defineProps<{ wanted?: boolean }>()
const item = defineModel<FeedItem>('item', { required: true })
const path = `/habits/${item.value.habit.id}/entries/${item.value.user.id}/${item.value.day}`
const habitTo = computed(() => {
  if (item.value.user.id === session.user?.id) return `/habits/${item.value.habit.id}`
  if (item.value.habit.group_id) return `/groups/${item.value.habit.group_id}`
  return undefined
})
const reactions = useTemplateRef('reactions')
const comments = useTemplateRef('comments')
const writing = ref(false)
async function toggleWriting() {
  writing.value = !writing.value
  await nextTick()
  if (writing.value) comments.value?.focus()
}

async function reload() {
  item.value = await api<FeedItem>('GET', path)
}

// Not `dblclick`, which phones do not send reliably.
let lastTap = -Infinity
const burst = ref(0)
function tap(event: MouseEvent) {
  const double = event.timeStamp - lastTap < 300
  lastTap = double ? -Infinity : event.timeStamp
  if (!double || item.value.habit.archived) return
  burst.value++
  return reactions.value?.like()
}
</script>

<template>
  <Card
    class="scroll-mt-4 gap-0 py-0"
    :class="[`habit-${item.habit.color}`, wanted && 'ring-2 ring-(--habit)']"
    :data-wanted="wanted || undefined"
  >
    <div class="flex items-center gap-3 px-4 py-3">
      <UserAvatar :user="item.user" class="size-9" />
      <div class="min-w-0 flex-1">
        <p class="truncate font-medium">
          {{ item.user.username }}
          <span v-if="item.user.id === session.user?.id" class="font-normal text-muted-foreground"
            >({{ t('you') }})</span
          >
        </p>
        <time :datetime="item.day" class="block text-xs text-muted-foreground">{{ relativeDay(item.day, today) }}</time>
      </div>
    </div>
    <div class="flex items-center gap-3 bg-(--habit)/15 px-4 py-3">
      <span
        class="flex size-12 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-background text-2xl"
        >{{ item.habit.emoji }}</span
      >
      <div class="min-w-0">
        <RouterLink
          v-if="habitTo"
          :to="habitTo"
          class="rounded-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <h2 class="text-lg leading-snug font-semibold wrap-break-word">{{ item.habit.name }}</h2>
        </RouterLink>
        <h2 v-else class="text-lg leading-snug font-semibold wrap-break-word">{{ item.habit.name }}</h2>
        <p v-if="item.relapse" class="text-sm">{{ t('relapse') }}</p>
      </div>
    </div>
    <!-- The double tap is a shortcut, the reactions below do the same. -->
    <div v-if="item.photo" class="relative touch-manipulation select-none" @click="tap">
      <img
        :src="item.photo"
        :alt="`${item.user.username}, ${item.habit.name}: ${t('photo')}`"
        loading="lazy"
        draggable="false"
        class="max-h-160 min-h-40 w-full bg-muted object-cover"
      />
      <Heart
        v-if="burst"
        :key="burst"
        aria-hidden="true"
        class="like-burst pointer-events-none absolute inset-0 m-auto size-24 fill-white text-white drop-shadow-lg"
      />
    </div>
    <div class="grid grid-cols-[minmax(0,1fr)] gap-3 px-4 pt-2 pb-4">
      <div class="-ml-2.5 flex flex-wrap items-center gap-1.5">
        <ReactionBar
          ref="reactions"
          :path="path"
          :reactions="item.reactions"
          :archived="item.habit.archived"
          @changed="reload"
        />
        <Button
          variant="ghost"
          size="lg"
          class="rounded-full"
          :aria-label="`${item.user.username}: ${t('comments')} (${item.comments.length})`"
          :aria-expanded="writing"
          @click="toggleWriting"
          ><MessageCircle class="size-5" /> {{ item.comments.length || '' }}</Button
        >
      </div>
      <CommentList
        ref="comments"
        :preview="!wanted"
        :readonly="!writing"
        :path="path"
        :comments="item.comments"
        :owner-id="item.user.id"
        :archived="item.habit.archived"
        @changed="reload"
      />
    </div>
  </Card>
</template>
