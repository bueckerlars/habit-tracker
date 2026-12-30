<script setup lang="ts">
import { SendHorizontal, Trash2 } from '@lucide/vue'
import { ref } from 'vue'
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
  /** A prop, because an emit is lost if the dialog closes while the request runs. Works with @changed. */
  onChanged: () => unknown
}>()

const text = ref('')
const [sending, send] = useBusy(async () => {
  await api('POST', `${props.path}/comments`, { text: text.value })
  text.value = ''
  props.onChanged()
})

const target = ref<Comment>()
const deleting = ref(false)
function askToDelete(comment: Comment) {
  target.value = comment
  deleting.value = true
}
async function remove() {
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
  <section :aria-label="t('comments')" class="grid grid-cols-[minmax(0,1fr)] gap-3">
    <ul v-if="comments.length" class="grid grid-cols-[minmax(0,1fr)] gap-3">
      <li v-for="c in comments" :key="c.id" class="flex items-start gap-2">
        <UserAvatar :user="c.user" />
        <div class="min-w-0 flex-1">
          <p class="text-xs text-muted-foreground">
            <b class="font-medium text-foreground">{{ c.user.username }}</b> · {{ time(c) }}
          </p>
          <p class="wrap-break-word">{{ c.text }}</p>
        </div>
        <Button
          v-if="[c.user.id, ownerId].includes(session.user!.id)"
          variant="ghost"
          size="icon"
          :aria-label="`${c.user.username}: ${t('deleteComment')}`"
          @click="askToDelete(c)"
          ><Trash2
        /></Button>
      </li>
    </ul>
    <form v-if="!archived" class="flex gap-2" @submit.prevent="send">
      <Input
        v-model="text"
        required
        maxlength="500"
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
      :text="target?.text ?? ''"
      :action="t('delete')"
      @confirm="remove"
    />
  </section>
</template>
