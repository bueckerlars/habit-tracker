<script setup lang="ts">
import { Check, Flame, MessageCircle, Pointer } from '@lucide/vue'
import { useMediaQuery } from '@vueuse/core'
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import UserAvatar from '@/components/UserAvatar.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import EntryDialog from '@/features/habits/EntryDialog.vue'
import ReactionBar from '@/features/habits/ReactionBar.vue'
import YearGrid from '@/features/habits/YearGrid.vue'
import { streakText } from '@/features/habits/format'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { today } from '@/lib/clock'
import { amountText, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { MemberProgress, Progress } from '@/lib/types'

const props = defineProps<{
  entry: MemberProgress
  groupId: number
  /** A prop, because an emit is lost if the row is gone before the server answers. Works with @changed. */
  onChanged: () => unknown
}>()
const quit = computed(() => props.entry.habit.rule.kind === 'quit')
/** Only if it is not that of the group. */
const ownTarget = computed(() => {
  const { rule, defaults, unit } = props.entry.habit
  return defaults && rule.target !== defaults.target ? amountText(rule.target, unit) : ''
})
const day = ref<string>()
const full = ref<Progress>() // the group only knows the last year, but any day can be picked in the dialog
watch(day, async (value, old) => {
  if (!value || old) return
  const { habit, user } = props.entry
  full.value = (await api<MemberProgress>('GET', `/groups/${props.groupId}/habits/${habit.id}/${user.id}`)).habit
})
const [nudging, nudge] = useBusy(async () => {
  const { user } = props.entry
  try {
    await api('POST', `/groups/${props.groupId}/members/${user.id}/nudge`)
    toast.success(t('nudgeSent', user.username))
  } finally {
    await props.onChanged() // they may have finished in the meantime
  }
})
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
        <span v-if="ownTarget" class="text-xs text-muted-foreground max-sm:order-last max-sm:w-full"
          >{{ t('goalTarget') }}: {{ ownTarget }}</span
        >
        <span v-if="!quit || !entry.habit.days[today]" class="flex items-center gap-1 text-xs"
          ><Flame class="size-3.5" />
          {{ quit ? t('cleanDays', entry.habit.current) : streakText(entry.habit.rule, entry.habit.current) }}</span
        >
        <Badge v-if="quit && entry.habit.days[today]" variant="outline">{{ t('relapseToday') }}</Badge>
        <Badge v-else-if="!quit && !entry.habit.archived" :variant="entry.habit.done_today ? 'default' : 'outline'">
          <Check v-if="entry.habit.done_today" />
          {{
            entry.habit.done_today
              ? t('doneToday')
              : entry.habit.paused
                ? t('paused')
                : entry.habit.due
                  ? t('openToday')
                  : t('notDueShort')
          }}
        </Badge>
      </span>
      <YearGrid
        :days="entry.habit.days"
        :breaks="entry.habit.breaks"
        :since="entry.habit.since"
        :color="entry.habit.color"
        :unit="entry.habit.unit"
        :weeks="desktop ? undefined : 18"
      />
    </RouterLink>
    <button
      v-if="entry.habit.photo"
      type="button"
      class="justify-self-start rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
      @click="day = today"
    >
      <img
        :src="entry.habit.photo"
        :alt="`${entry.user.username}: ${t('photo')}`"
        class="size-20 rounded-lg object-cover"
      />
    </button>
    <div v-if="entry.habit.days[today] || entry.can_nudge" class="flex flex-wrap items-center gap-1.5">
      <Button
        v-if="entry.can_nudge"
        variant="outline"
        :aria-label="`${entry.user.username}: ${t(entry.nudged ? 'nudged' : 'nudge')}`"
        :disabled="entry.nudged || nudging"
        @click="nudge"
        ><component :is="entry.nudged ? Check : Pointer" /> {{ t(entry.nudged ? 'nudged' : 'nudge') }}</Button
      >
      <ReactionBar
        v-if="entry.habit.days[today]"
        :path="`/habits/${entry.habit.id}/entries/${entry.user.id}/${today}`"
        :reactions="entry.reactions"
        :archived="entry.habit.archived"
        @changed="onChanged"
      />
      <Button
        v-if="entry.habit.days[today]"
        variant="ghost"
        size="lg"
        class="rounded-full"
        :aria-label="`${entry.user.username}: ${t('comments')} (${entry.comments})`"
        @click="day = today"
        ><MessageCircle /> {{ entry.comments || '' }}</Button
      >
    </div>
    <EntryDialog
      v-model:day="day"
      :habit="full ?? entry.habit"
      :user-id="entry.user.id"
      :username="entry.user.username"
      @changed="onChanged"
    />
  </div>
</template>
