<script setup lang="ts">
import { ref } from 'vue'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import { Card, CardAction, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { syncPush } from '@/lib/push'
import { session } from '@/lib/session'

const changing = ref(false)
const current = ref('')
const next = ref('')

function open() {
  current.value = next.value = ''
  changing.value = true
}
const [busy, change] = useBusy(async () => {
  await api('PUT', '/me/password', { current: current.value, new: next.value })
  changing.value = false
  toast.success(t('passwordChanged'))
  await syncPush() // this device has a new session
})
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('password') }}</CardTitle>
      <CardDescription>{{ t('passwordText') }}</CardDescription>
      <CardAction
        ><Button variant="outline" @click="open">{{ t('changePassword') }}</Button></CardAction
      >
    </CardHeader>
  </Card>
  <Dialog v-model:open="changing">
    <DialogContent>
      <form class="grid gap-4" @submit.prevent="change">
        <DialogHeader>
          <DialogTitle>{{ t('changePassword') }}</DialogTitle>
          <DialogDescription>{{ t('passwordText') }}</DialogDescription>
        </DialogHeader>
        <input type="text" autocomplete="username" :value="session.user?.username" hidden />
        <div class="grid gap-2">
          <Label for="current">{{ t('currentPassword') }}</Label>
          <Input id="current" v-model="current" type="password" required autocomplete="current-password" />
        </div>
        <div class="grid gap-2">
          <Label for="new">{{ t('newPassword') }}</Label>
          <Input id="new" v-model="next" type="password" required minlength="8" autocomplete="new-password" />
          <p class="text-xs text-muted-foreground">{{ t('passwordHint') }}</p>
        </div>
        <DialogFooter
          ><Button type="submit" :disabled="busy">{{ t('save') }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
</template>
