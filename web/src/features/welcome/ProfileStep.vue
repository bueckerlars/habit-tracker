<script setup lang="ts">
import { ref } from 'vue'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import AvatarPicker from '@/features/account/AvatarPicker.vue'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { User } from '@/lib/types'

const props = defineProps<{ user: User }>()
const emit = defineEmits<{ next: [] }>()
const description = ref(props.user.description)

const [busy, save] = useBusy(async () => {
  if (description.value !== props.user.description) {
    const { username } = props.user
    session.user = await api<User>('PUT', '/me/profile', { username, description: description.value })
  }
  emit('next')
})
</script>

<template>
  <AvatarPicker :user="user" />
  <form class="grid gap-6" @submit.prevent="save">
    <div class="grid gap-2">
      <Label for="welcome-description"
        >{{ t('description') }} <span class="font-normal text-muted-foreground">({{ t('optional') }})</span></Label
      >
      <Textarea id="welcome-description" v-model="description" maxlength="200" />
    </div>
    <div class="flex justify-end gap-2">
      <Button type="button" variant="ghost" size="lg" @click="$emit('next')">{{ t('skip') }}</Button>
      <Button type="submit" size="lg" :disabled="busy">{{ t('next') }}</Button>
    </div>
  </form>
</template>
