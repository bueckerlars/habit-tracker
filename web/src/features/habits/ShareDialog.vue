<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import type { Group, Progress } from '@/lib/types'

const props = defineProps<{ habit: Progress }>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ saved: [] }>()
const groups = ref<Group[]>()
const selected = ref<number[]>([])

watch(open, async (isOpen) => {
  if (!isOpen) return
  selected.value = [...props.habit.shares]
  groups.value = await api<Group[]>('GET', '/groups')
})

const [busy, save] = useBusy(async () => {
  await api('PUT', `/habits/${props.habit.id}/shares`, { group_ids: selected.value })
  open.value = false
  toast.success(t('saved'))
  emit('saved')
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>{{ t('shareTitle') }}</DialogTitle>
        <DialogDescription>{{ t('shareText') }}</DialogDescription>
      </DialogHeader>
      <template v-if="groups && !groups.length">
        <p>{{ t('noGroupsToShare') }}</p>
        <DialogFooter
          ><Button as-child
            ><RouterLink to="/groups">{{ t('toGroups') }}</RouterLink></Button
          ></DialogFooter
        >
      </template>
      <div v-for="g in groups" :key="g.id" class="flex items-center justify-between gap-3">
        <Label :for="`group-${g.id}`" class="min-w-0 flex-1 py-1">{{ g.name }}</Label>
        <Switch
          :id="`group-${g.id}`"
          :model-value="selected.includes(g.id)"
          @update:model-value="selected = $event ? [...selected, g.id] : selected.filter((id) => id !== g.id)"
        />
      </div>
      <DialogFooter v-if="groups?.length"
        ><Button :disabled="busy" @click="save">{{ t('save') }}</Button></DialogFooter
      >
    </DialogContent>
  </Dialog>
</template>
