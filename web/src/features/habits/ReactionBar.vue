<script setup lang="ts">
import { SmilePlus } from '@lucide/vue'
import { computed, ref } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Reaction } from '@/lib/types'

const props = defineProps<{
  /** API path of the entry. */
  path: string
  reactions: Reaction[]
  /** Archived entries only allow taking back a reaction. */
  archived?: boolean
  /** A prop, because an emit is lost if the dialog closes while the request runs. Works with @changed. */
  onChanged: () => unknown
}>()

const LIKE = '❤️'
const EMOJIS = ['👏', '🔥', '💪', LIKE, '😂'] // as in internal/domain/entry.go
const options = computed(() =>
  EMOJIS.map((emoji) => {
    const users = props.reactions.filter((r) => r.emoji === emoji).map((r) => r.user)
    return { emoji, names: users.map((u) => u.username).join(', '), count: users.length, mine: users.some((u) => u.id === session.user?.id) } // prettier-ignore
  }),
)

const [busy, toggle] = useBusy(async (emoji: string, on: boolean) => {
  await api('PUT', `${props.path}/reactions`, { emoji, on })
  props.onChanged()
})
const removing = ref('') // the emoji to take back once confirmed
const confirming = ref(false)
function choose(emoji: string, mine: boolean) {
  if (!mine) return toggle(emoji, true)
  removing.value = emoji
  confirming.value = true
}
defineExpose({
  /** Adds ❤️, but never takes it back, like the double tap in other apps. */
  like: () => {
    if (!props.archived && !options.value.find((o) => o.emoji === LIKE)!.mine) return toggle(LIKE, true)
  },
})
</script>

<template>
  <div role="group" :aria-label="t('reactions')" class="flex flex-wrap gap-1.5">
    <button
      v-for="o in options.filter((o) => o.count)"
      :key="o.emoji"
      type="button"
      class="flex h-9 min-w-11 items-center justify-center gap-1 rounded-full border px-2.5 text-sm tabular-nums transition outline-none focus-visible:ring-3 focus-visible:ring-ring/50 enabled:hover:bg-muted"
      :class="o.mine && 'border-foreground/60 bg-muted'"
      :disabled="busy || (archived && !o.mine)"
      :aria-pressed="o.mine"
      :aria-label="`${o.emoji} ${o.names}`"
      :title="o.names"
      @click="choose(o.emoji, o.mine)"
    >
      {{ o.emoji }} <span>{{ o.count }}</span>
    </button>
    <DropdownMenu v-if="!archived">
      <DropdownMenuTrigger as-child>
        <Button variant="ghost" size="icon-lg" class="rounded-full" :aria-label="t('react')"><SmilePlus /></Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" class="flex w-auto min-w-0">
        <DropdownMenuItem
          v-for="o in options"
          :key="o.emoji"
          class="size-10 justify-center text-xl"
          :class="o.mine && 'bg-muted'"
          @select="choose(o.emoji, o.mine)"
          >{{ o.emoji }}</DropdownMenuItem
        >
      </DropdownMenuContent>
    </DropdownMenu>
    <ConfirmDialog
      v-model:open="confirming"
      :title="t('removeReaction')"
      :text="t('removeReactionText', removing)"
      :action="t('remove')"
      @confirm="toggle(removing, false)"
    />
  </div>
</template>
