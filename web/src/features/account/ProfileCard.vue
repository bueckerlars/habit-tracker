<script setup lang="ts">
import { computed, ref } from 'vue'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { User } from '@/lib/types'
import AvatarPicker from './AvatarPicker.vue'

const props = defineProps<{ user: User }>()
const username = ref(props.user.username)
const description = ref(props.user.description)
const changed = computed(() => username.value !== props.user.username || description.value !== props.user.description)

const [saving, save] = useBusy(async () => {
  const user = await api<User>('PUT', '/me/profile', { username: username.value, description: description.value })
  session.user = user
  username.value = user.username
  description.value = user.description
  toast.success(t('saved'))
})
</script>

<template>
  <Card>
    <CardHeader>
      <CardDescription>{{ t('profileText') }}</CardDescription>
    </CardHeader>
    <CardContent class="grid gap-4">
      <AvatarPicker :user="user" />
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
