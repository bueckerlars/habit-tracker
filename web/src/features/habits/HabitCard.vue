<script setup lang="ts">
import { Camera, ChevronRight, Flame, Share2, Users } from '@lucide/vue'
import { ref } from 'vue'
import { RouterLink } from 'vue-router'
import { Card, CardContent } from '@/components/ui/card'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Progress } from '@/lib/types'
import CheckControl from './CheckControl.vue'
import DayDialog from './DayDialog.vue'
import HabitMenu from './HabitMenu.vue'
import PhotoButton from './PhotoButton.vue'
import YearGrid from './YearGrid.vue'
import { scheduleText, streakText } from './format'

defineProps<{
  habit: Progress
  canMoveUp?: boolean
  canMoveDown?: boolean
  /** A prop, because an emit is lost once the card is gone, for example when archiving is undone. Works with @reload. */
  onReload: () => unknown
  /** See CheckControl.vue. Works with @updated. */
  onUpdated?: (habit: Progress) => unknown
}>()
defineEmits<{ move: [offset: number] }>()
const day = ref<string>()
</script>

<template>
  <Card>
    <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-4">
      <div class="flex flex-wrap items-center gap-3">
        <RouterLink
          :to="`/habits/${habit.id}`"
          class="flex min-w-0 flex-1 items-center gap-3 rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <span class="flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-muted text-xl">{{
            habit.emoji
          }}</span>
          <span class="min-w-0">
            <span class="block truncate text-base font-medium">{{ habit.name }}</span>
            <span class="flex flex-wrap items-center gap-x-2.5 text-xs text-muted-foreground">
              <span class="flex items-center gap-1 text-foreground" :title="t('currentStreak')"
                ><Flame class="size-3.5" /> {{ streakText(habit.rule, habit.current) }}</span
              >
              <span v-if="habit.paused">{{ t('paused') }}</span>
              <span v-else-if="habit.rule.kind !== 'quit'">{{
                habit.rule.kind === 'weekly' && !habit.archived
                  ? t('thisWeek', habit.week_done, habit.rule.times)
                  : scheduleText(habit.rule)
              }}</span>
              <span v-if="habit.group_id" class="flex min-w-0 items-center gap-1"
                ><Users class="size-3.5 shrink-0" /> <span class="truncate">{{ habit.group_name }}</span></span
              >
              <Share2
                v-else-if="habit.shares.length"
                class="size-3.5"
                role="img"
                :aria-label="t('sharedWith', habit.shares.length)"
              />
            </span>
          </span>
          <ChevronRight class="ml-auto size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
        </RouterLink>
        <CheckControl v-if="!habit.archived" :habit="habit" @updated="onUpdated?.($event)" />
        <HabitMenu
          :habit="habit"
          :can-move-up="canMoveUp"
          :can-move-down="canMoveDown"
          @changed="onReload"
          @removed="onReload"
          @move="$emit('move', $event)"
        />
      </div>
      <YearGrid
        :days="habit.days"
        :breaks="habit.breaks"
        :since="habit.since"
        :color="habit.color"
        :unit="habit.unit"
        :interactive="habit.archived ? undefined : 'all'"
        @select="day = $event"
      />
      <template v-if="habit.days[today] && !habit.archived">
        <button
          v-if="habit.photo"
          type="button"
          class="justify-self-start rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          @click="day = today"
        >
          <img :src="habit.photo" :alt="`${habit.name}: ${t('photo')}`" class="size-20 rounded-lg object-cover" />
        </button>
        <PhotoButton
          v-else-if="habit.rule.kind !== 'quit'"
          :path="`/habits/${habit.id}/entries/${session.user!.id}/${today}`"
          class="justify-self-start"
          @changed="onReload"
          ><Camera /> {{ t('addPhoto') }}</PhotoButton
        >
      </template>
      <DayDialog v-model:day="day" :habit="habit" @updated="onUpdated?.($event)" />
    </CardContent>
  </Card>
</template>
