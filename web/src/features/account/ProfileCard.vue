<script setup lang="ts">
import { computed, ref, useTemplateRef } from 'vue'
import { toast } from 'vue-sonner'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { toAvatar } from '@/lib/image'
import { session } from '@/lib/session'
import type { User } from '@/lib/types'

const props = defineProps<{ user: User }>()
const username = ref(props.user.username)
const description = ref(props.user.description)
const changed = computed(() => username.value !== props.user.username || description.value !== props.user.description)
const picker = useTemplateRef('picker')

const [saving, save] = useBusy(async () => {
  const user = await api<User>('PUT', '/me/profile', { username: username.value, description: description.value })
  session.user = user
  username.value = user.username
  description.value = user.description
  toast.success(t('saved'))
})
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
  <Card>
    <CardHeader>
      <CardTitle>{{ t('profile') }}</CardTitle>
      <CardDescription>{{ t('profileText') }}</CardDescription>
    </CardHeader>
    <CardContent class="grid gap-4">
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
      <form class="grid gap-4" @submit.prevent="save">
        <div class="grid gap-2">
          <Label for="profile-username">{{ t('username') }}</Label>
          <Input
            id="profile-username"
            v-model="username"
            required
            minlength="2"
            maxlength="30"
            pattern="[A-Za-z0-9._\-]+"
            :title="t('usernameHint')"
            autocomplete="username"
            autocapitalize="none"
            spellcheck="false"
          />
          <p class="text-xs text-muted-foreground">{{ t('usernameChangeHint') }}</p>
        </div>
        <div class="grid gap-2">
          <Label for="profile-description"
            >{{ t('description') }} <span class="font-normal text-muted-foreground">({{ t('optional') }})</span></Label
          >
          <Textarea id="profile-description" v-model="description" maxlength="200" />
        </div>
        <Button type="submit" class="justify-self-start" :disabled="saving || !changed">{{ t('save') }}</Button>
      </form>
    </CardContent>
  </Card>
</template>
