<script setup lang="ts">
import { Heart, SendHorizontal, Trash2, X } from '@lucide/vue'
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { locale, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Comment } from '@/lib/types'

const props = defineProps<{
  /** API path of the entry. */
  path: string
  comments: Comment[]
  /** Whose entry it is. They can delete every comment. */
  ownerId: number
  archived: boolean
  /** Shows only the latest threads with their latest reply until asked for all. */
  preview?: boolean
  /** Leaves out the field to write one, except for a reply. */
  readonly?: boolean
  /** A prop, because an emit is lost if the dialog closes while the request runs. Works with @changed. */
  onChanged: () => unknown
}>()

const PREVIEW = 2
const all = ref(false)
const repliesTo = (c: Comment) => props.comments.filter((r) => r.parent_id === c.id)
const shown = computed(() => {
  const short = props.preview && !all.value
  const threads = props.comments.filter((c) => !c.parent_id)
  return threads.slice(short ? -PREVIEW : 0).flatMap((c) => [c, ...repliesTo(c).slice(short ? -1 : 0)])
})

const form = useTemplateRef('form')
const focus = () => form.value?.querySelector('input')?.focus()
defineExpose({ focus })

const answering = ref<Comment>()
async function answer(comment: Comment) {
  answering.value = comment
  await nextTick()
  focus()
}
// The comment button of a post starts or ends a comment of its own.
watch(
  () => props.readonly,
  () => (answering.value = undefined),
)

const text = ref('')
const [sending, send] = useBusy(async () => {
  await api('POST', `${props.path}/comments`, { text: text.value, reply_to: answering.value?.id ?? 0 })
  text.value = ''
  answering.value = undefined
  props.onChanged()
})

const likes = (c: Comment) => c.likes.some((u) => u.id === session.user?.id)
const [liking, setLike] = useBusy(async (comment: Comment, on: boolean) => {
  await api('PUT', `${props.path}/comments/${comment.id}/like`, { on })
  props.onChanged()
})
const unliking = ref(false)
function like(comment: Comment) {
  if (!likes(comment)) return setLike(comment, true)
  target.value = comment
  unliking.value = true
}

const target = ref<Comment>()
const deleting = ref(false)
function askToDelete(comment: Comment) {
  target.value = comment
  deleting.value = true
}
async function remove() {
  answering.value = undefined // it may be the deleted one
  try {
    await api('DELETE', `${props.path}/comments/${target.value!.id}`)
  } finally {
    props.onChanged() // it may already be gone
  }
}
const time = (c: Comment) =>
  new Date(c.created_at * 1000).toLocaleString(locale.value, { dateStyle: 'medium', timeStyle: 'short' })
</script>

<template>
  <section :aria-label="t('comments')" class="grid grid-cols-[minmax(0,1fr)] gap-3 empty:hidden">
    <button
      v-if="shown.length < comments.length"
      type="button"
      class="justify-self-start rounded-sm text-sm text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
      @click="all = true"
    >
      {{ t('allComments', comments.length) }}
    </button>
    <ul v-if="comments.length" class="grid grid-cols-[minmax(0,1fr)] gap-3">
      <li v-for="c in shown" :key="c.id" class="flex items-start gap-2" :class="{ 'pl-10': c.parent_id }">
        <UserAvatar :user="c.user" />
        <div class="min-w-0 flex-1">
          <p class="text-xs text-muted-foreground">
            <b class="font-medium text-foreground">{{ c.user.username }}</b> · {{ time(c) }}
          </p>
          <p class="wrap-break-word">
            <template v-if="c.reply_to"
              ><span class="font-medium">@{{ c.reply_to }}</span
              >{{ ' ' }}</template
            >{{ c.text }}
          </p>
          <div class="-ml-2 flex items-center text-muted-foreground">
            <Button
              variant="ghost"
              size="sm"
              class="px-2 tabular-nums pointer-coarse:h-9"
              :disabled="liking || (archived && !likes(c))"
              :aria-pressed="likes(c)"
              :aria-label="`${c.user.username}: ${t('likeComment')} (${c.likes.length})`"
              :title="c.likes.map((u) => u.username).join(', ')"
              @click="like(c)"
              ><Heart :class="likes(c) && 'fill-red-500 text-red-500'" /> {{ c.likes.length || '' }}</Button
            >
            <Button
              v-if="!archived"
              variant="ghost"
              size="sm"
              class="px-2 pointer-coarse:h-9"
              :aria-label="`${c.user.username}: ${t('reply')}`"
              @click="answer(c)"
              >{{ t('reply') }}</Button
            >
          </div>
        </div>
        <Button
          v-if="[c.user.id, ownerId].includes(session.user!.id)"
          variant="ghost"
          size="icon"
          class="-mr-2"
          :aria-label="`${c.user.username}: ${t('deleteComment')}`"
          @click="askToDelete(c)"
          ><Trash2
        /></Button>
      </li>
    </ul>
    <form v-if="!archived && (!readonly || answering)" ref="form" class="flex flex-wrap gap-2" @submit.prevent="send">
      <p v-if="answering" class="flex w-full items-center justify-between text-sm text-muted-foreground">
        <span class="truncate">{{ t('replyTo', answering.user.username) }}</span>
        <Button type="button" variant="ghost" size="icon" :aria-label="t('cancelReply')" @click="answering = undefined"
          ><X
        /></Button>
      </p>
      <Input
        v-model="text"
        required
        maxlength="500"
        class="flex-1 scroll-mb-24"
        autocomplete="off"
        :aria-label="t('comment')"
        :placeholder="t('comment')"
      />
      <Button type="submit" size="icon" :disabled="sending || !text.trim()" :aria-label="t('send')"
        ><SendHorizontal
      /></Button>
    </form>
    <ConfirmDialog
      v-model:open="deleting"
      :title="t('deleteCommentTitle')"
      :text="target && repliesTo(target).length ? t('deleteReplies') : (target?.text ?? '')"
      :action="t('delete')"
      @confirm="remove"
    />
    <ConfirmDialog
      v-model:open="unliking"
      :title="t('removeReaction')"
      :text="t('removeReactionText', '❤️')"
      :action="t('remove')"
      @confirm="setLike(target!, false)"
    />
  </section>
</template>
