<script setup lang="ts">
import { SmilePlus } from '@lucide/vue'
import { computed, ref } from 'vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Reaction } from '@/lib/types'

const props = defineProps<{
  /** API path of the entry. */
  path: string
  reactions: Reaction[]
  /** Archived entries only allow taking back a reaction. */
  archived?: boolean
}>()
const emit = defineEmits<{ changed: [] }>()

const EMOJIS = ['👏', '🔥', '💪', '❤️', '😂'] // as in internal/domain/entry.go
const options = computed(() =>
  EMOJIS.map((emoji) => {
    const users = props.reactions.filter((r) => r.emoji === emoji).map((r) => r.user)
    return { emoji, names: users.map((u) => u.username).join(', '), count: users.length, mine: users.some((u) => u.id === session.user?.id) } // prettier-ignore
  }),
)

const busy = ref(false)
async function toggle(emoji: string, on: boolean) {
  busy.value = true
  try {
    await api('PUT', `${props.path}/reactions`, { emoji, on })
    emit('changed')
  } finally {
    busy.value = false
  }
}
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
      @click="toggle(o.emoji, !o.mine)"
    >
      {{ o.emoji }} <span>{{ o.count }}</span>
    </button>
    <DropdownMenu v-if="!archived">
      <DropdownMenuTrigger as-child>
        <Button variant="ghost" size="icon-lg" class="rounded-full" :disabled="busy" :aria-label="t('react')"
          ><SmilePlus
        /></Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" class="flex w-auto min-w-0">
        <DropdownMenuItem
          v-for="o in options"
          :key="o.emoji"
          class="size-10 justify-center text-xl"
          :class="o.mine && 'bg-muted'"
          @select="toggle(o.emoji, !o.mine)"
          >{{ o.emoji }}</DropdownMenuItem
        >
      </DropdownMenuContent>
    </DropdownMenu>
  </div>
</template>
