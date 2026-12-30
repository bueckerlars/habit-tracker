<script setup lang="ts">
import { ref, useTemplateRef } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { toAvatar } from '@/lib/image'
import { session } from '@/lib/session'
import type { User } from '@/lib/types'

defineProps<{ user: User }>()
const picker = useTemplateRef('picker')

const [uploading, upload] = useBusy(async () => {
  const file = picker.value?.files?.[0]
  if (!file) return
  picker.value!.value = '' // so that the same file can be chosen again
  session.user = await api<User>('PUT', '/me/avatar', { image: await toAvatar(file) })
})
const confirming = ref(false)
const [removing, removePicture] = useBusy(async () => {
  session.user = await api<User>('DELETE', '/me/avatar')
})
</script>

<template>
  <div class="flex flex-wrap items-center gap-3">
    <UserAvatar :user="user" class="size-16 text-lg" />
    <input ref="picker" type="file" accept="image/*" hidden :aria-label="t('picture')" @change="upload" />
    <Button variant="outline" :disabled="uploading" @click="picker?.click()">{{ t('choosePicture') }}</Button>
    <Button v-if="user.avatar" variant="ghost" :disabled="removing" @click="confirming = true">{{
      t('removePicture')
    }}</Button>
  </div>
  <ConfirmDialog
    v-model:open="confirming"
    :title="t('removePictureTitle')"
    :text="t('removePictureText')"
    :action="t('remove')"
    @confirm="removePicture"
  />
</template>
