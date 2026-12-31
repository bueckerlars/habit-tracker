<script setup lang="ts">
import {
  Archive,
  ArchiveRestore,
  ArrowDown,
  ArrowUp,
  Bell,
  ListFilter,
  LogOut,
  MoreVertical,
  Pause,
  Pencil,
  Share2,
  Target,
  Trash2,
} from '@lucide/vue'
import { computed, ref } from 'vue'
import { toast } from 'vue-sonner'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'
import { t } from '@/lib/i18n'
import type { Habit, Progress } from '@/lib/types'
import BreakDialog from './BreakDialog.vue'
import HabitDialog from './HabitDialog.vue'
import OwnDialog from './OwnDialog.vue'
import PlaceDialog from './PlaceDialog.vue'
import ReminderDialog from './ReminderDialog.vue'
import ShareDialog from './ShareDialog.vue'

const props = defineProps<{
  habit: Habit | Progress
  canMoveUp?: boolean
  canMoveDown?: boolean
  /** A prop, because an emit is lost once the menu is gone, for example when archiving is undone. Works with @changed. */
  onChanged: () => unknown
}>()
const emit = defineEmits<{ removed: []; move: [offset: number] }>()

const quit = computed(() => props.habit.rule.kind === 'quit')
const editing = ref(false)
const sharing = ref(false)
const pausing = ref(false)
const reminding = ref(false)
const placing = ref(false)
const aiming = ref(false)
const deleting = ref(false)
const leaving = ref(false)

async function remove(action: string) {
  await api('DELETE', `/habits/${props.habit.id}${action}`)
  emit('removed')
}
async function archive() {
  const path = `/habits/${props.habit.id}`
  await api('POST', `${path}/archive`)
  toast.success(t('archivedToast'), { action: { label: t('undo'), onClick: () => restore(path) } })
  props.onChanged()
}
async function restore(path = `/habits/${props.habit.id}`) {
  await api('POST', `${path}/restore`)
  toast.success(t('restoredToast'))
  props.onChanged()
}
</script>

<template>
  <DropdownMenu v-if="habit.can_edit || habit.joined">
    <DropdownMenuTrigger as-child>
      <Button variant="ghost" size="icon" class="-mr-2" :aria-label="`${habit.name}: ${t('more')}`"
        ><MoreVertical
      /></Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="w-52">
      <template v-if="!habit.archived">
        <DropdownMenuItem v-if="habit.can_edit" @select="editing = true"><Pencil /> {{ t('edit') }}</DropdownMenuItem>
        <DropdownMenuItem v-if="!habit.group_id && 'shares' in habit" @select="sharing = true"
          ><Share2 /> {{ t('share') }}</DropdownMenuItem
        >
        <DropdownMenuItem v-if="habit.group_id && habit.joined && !quit" @select="aiming = true"
          ><Target /> {{ t('ownTarget') }}…</DropdownMenuItem
        >
        <DropdownMenuItem v-if="habit.joined && !habit.can_edit && !quit" @select="reminding = true"
          ><Bell /> {{ t('reminder') }}…</DropdownMenuItem
        >
        <DropdownMenuItem v-if="habit.joined && !habit.can_edit" @select="placing = true"
          ><ListFilter /> {{ t('place') }}…</DropdownMenuItem
        >
        <DropdownMenuItem v-if="habit.joined && !quit" @select="pausing = true"
          ><Pause /> {{ t('break') }}…</DropdownMenuItem
        >
        <DropdownMenuSeparator v-if="canMoveUp || canMoveDown" />
        <DropdownMenuItem v-if="canMoveUp" @select="emit('move', -1)"><ArrowUp /> {{ t('moveUp') }}</DropdownMenuItem>
        <DropdownMenuItem v-if="canMoveDown" @select="emit('move', 1)"
          ><ArrowDown /> {{ t('moveDown') }}</DropdownMenuItem
        >
        <DropdownMenuSeparator v-if="habit.can_edit || canMoveUp || canMoveDown" />
        <DropdownMenuItem v-if="habit.can_edit" @select="archive"><Archive /> {{ t('doArchive') }}</DropdownMenuItem>
      </template>
      <template v-else-if="habit.can_edit">
        <DropdownMenuItem @select="restore()"><ArchiveRestore /> {{ t('restore') }}</DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem variant="destructive" @select="deleting = true"
          ><Trash2 /> {{ t('delete') }}</DropdownMenuItem
        >
      </template>
      <DropdownMenuItem v-if="habit.group_id && habit.joined" @select="leaving = true"
        ><LogOut /> {{ t('leaveHabit') }}</DropdownMenuItem
      >
    </DropdownMenuContent>
  </DropdownMenu>
  <HabitDialog v-model:open="editing" :habit="habit" @saved="onChanged" />
  <ShareDialog v-if="'shares' in habit" v-model:open="sharing" :habit="habit" @saved="onChanged" />
  <ReminderDialog v-model:open="reminding" :habit="habit" @changed="onChanged" />
  <OwnDialog v-model:open="aiming" :habit="habit" @changed="onChanged" />
  <PlaceDialog v-model:open="placing" :habit="habit" @changed="onChanged" />
  <BreakDialog v-model:open="pausing" :habit="habit" @changed="onChanged" />
  <ConfirmDialog
    v-model:open="deleting"
    :title="t('deleteHabit')"
    :action="t('delete')"
    :text="habit.group_id ? t('deleteGroupHabitText') : t('deleteHabitText')"
    @confirm="remove('')"
  />
  <ConfirmDialog
    v-model:open="leaving"
    :title="t('leaveHabit')"
    :text="t('leaveHabitText')"
    :action="t('leaveHabit')"
    @confirm="remove('/membership')"
  />
</template>
