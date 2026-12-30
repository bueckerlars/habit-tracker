<script setup lang="ts">
import { Archive, ArchiveRestore, ArrowDown, ArrowUp, LogOut, MoreVertical, Pencil, Share2, Trash2 } from '@lucide/vue'
import { ref } from 'vue'
import { toast } from 'vue-sonner'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'
import { t } from '@/lib/i18n'
import type { Habit, Progress } from '@/lib/types'
import HabitDialog from './HabitDialog.vue'
import ShareDialog from './ShareDialog.vue'

const props = defineProps<{ habit: Habit | Progress; canMoveUp?: boolean; canMoveDown?: boolean }>()
const emit = defineEmits<{ changed: []; removed: []; move: [offset: number] }>()

const editing = ref(false)
const sharing = ref(false)
const deleting = ref(false)
const leaving = ref(false)

async function run(method: string, action: string, event: 'changed' | 'removed') {
  await api(method, `/habits/${props.habit.id}${action}`)
  if (action === '/archive') toast.success(t('archivedToast'))
  if (event === 'changed') emit('changed')
  else emit('removed')
}
</script>

<template>
  <DropdownMenu v-if="habit.can_edit || habit.joined">
    <DropdownMenuTrigger as-child>
      <Button variant="ghost" size="icon" :aria-label="`${habit.name}: ${t('more')}`"><MoreVertical /></Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="w-52">
      <template v-if="!habit.archived">
        <DropdownMenuItem v-if="habit.can_edit" @select="editing = true"><Pencil /> {{ t('edit') }}</DropdownMenuItem>
        <DropdownMenuItem v-if="!habit.group_id && 'shares' in habit" @select="sharing = true"
          ><Share2 /> {{ t('share') }}</DropdownMenuItem
        >
        <DropdownMenuItem v-if="canMoveUp" @select="emit('move', -1)"><ArrowUp /> {{ t('moveUp') }}</DropdownMenuItem>
        <DropdownMenuItem v-if="canMoveDown" @select="emit('move', 1)"
          ><ArrowDown /> {{ t('moveDown') }}</DropdownMenuItem
        >
        <DropdownMenuItem v-if="habit.can_edit" @select="run('POST', '/archive', 'changed')"
          ><Archive /> {{ t('doArchive') }}</DropdownMenuItem
        >
      </template>
      <template v-else-if="habit.can_edit">
        <DropdownMenuItem @select="run('POST', '/restore', 'changed')"
          ><ArchiveRestore /> {{ t('restore') }}</DropdownMenuItem
        >
        <DropdownMenuItem variant="destructive" @select="deleting = true"
          ><Trash2 /> {{ t('delete') }}</DropdownMenuItem
        >
      </template>
      <DropdownMenuItem v-if="habit.group_id && habit.joined" @select="leaving = true"
        ><LogOut /> {{ t('leaveHabit') }}</DropdownMenuItem
      >
    </DropdownMenuContent>
  </DropdownMenu>
  <HabitDialog v-model:open="editing" :habit="habit" @saved="emit('changed')" />
  <ShareDialog v-if="'shares' in habit" v-model:open="sharing" :habit="habit" @saved="emit('changed')" />
  <ConfirmDialog
    v-model:open="deleting"
    :title="t('deleteHabit')"
    :action="t('delete')"
    :text="habit.group_id ? t('deleteGroupHabitText') : t('deleteHabitText')"
    @confirm="run('DELETE', '', 'removed')"
  />
  <ConfirmDialog
    v-model:open="leaving"
    :title="t('leaveHabit')"
    :text="t('leaveHabitText')"
    :action="t('leaveHabit')"
    @confirm="run('DELETE', '/membership', 'removed')"
  />
</template>
