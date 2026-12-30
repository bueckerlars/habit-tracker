<script setup lang="ts">
import { Check, Flame } from '@lucide/vue'
import { useMediaQuery } from '@vueuse/core'
import { RouterLink } from 'vue-router'
import UserAvatar from '@/components/UserAvatar.vue'
import { Badge } from '@/components/ui/badge'
import ReactionBar from '@/features/habits/ReactionBar.vue'
import YearGrid from '@/features/habits/YearGrid.vue'
import { streakText } from '@/features/habits/format'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { MemberProgress } from '@/lib/types'

defineProps<{ entry: MemberProgress; groupId: number }>()
defineEmits<{ changed: [] }>()
const desktop = useMediaQuery('(min-width: 768px)')
</script>

<template>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-2">
    <RouterLink
      :to="`/groups/${groupId}/habits/${entry.habit.id}/${entry.user.id}`"
      class="-mx-2 grid grid-cols-[minmax(0,1fr)] gap-3 rounded-lg p-2 outline-none hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring"
    >
      <span class="flex flex-wrap items-center gap-x-3 gap-y-1">
        <UserAvatar :user="entry.user" class="size-6 text-[10px]" />
        <span class="min-w-0 flex-1 truncate font-medium">
          {{ entry.user.username }}
          <span v-if="entry.user.id === session.user?.id" class="font-normal text-muted-foreground"
            >({{ t('you') }})</span
          >
        </span>
        <span class="flex items-center gap-1 text-xs"
          ><Flame class="size-3.5" /> {{ streakText(entry.habit.rule, entry.habit.current) }}</span
        >
        <Badge v-if="!entry.habit.archived" :variant="entry.habit.done_today ? 'default' : 'outline'">
          <Check v-if="entry.habit.done_today" />
          {{ entry.habit.done_today ? t('doneToday') : entry.habit.due ? t('openToday') : t('notDueShort') }}
        </Badge>
      </span>
      <YearGrid :days="entry.habit.days" :color="entry.habit.color" :weeks="desktop ? undefined : 18" />
    </RouterLink>
    <ReactionBar
      v-if="entry.habit.days[today]"
      :path="`/habits/${entry.habit.id}/entries/${entry.user.id}/${today}`"
      :reactions="entry.reactions"
      :archived="entry.habit.archived"
      @changed="$emit('changed')"
    />
  </div>
</template>
