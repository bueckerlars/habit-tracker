<script setup lang="ts">
import { ref } from 'vue'
import PageHeader from '@/components/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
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
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { api, loadSession } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { locale, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import { theme } from '@/lib/theme'
import PasskeysCard from './PasskeysCard.vue'
import PasswordCard from './PasswordCard.vue'
import ProfileCard from './ProfileCard.vue'
import VersionInfo from './VersionInfo.vue'

const themeChoice = theme.store
const deleting = ref(false)
const confirmation = ref('')

function askToDelete() {
  confirmation.value = ''
  deleting.value = true
}
const [busy, deleteAccount] = useBusy(async () => {
  await api('DELETE', '/me', { password: confirmation.value })
  await loadSession()
})
</script>

<template>
  <PageHeader :title="t('settings')" />
  <div class="grid max-w-2xl gap-4">
    <ProfileCard v-if="session.user" :user="session.user" />
    <Card>
      <CardHeader
        ><CardTitle>{{ t('appearance') }}</CardTitle></CardHeader
      >
      <CardContent class="grid gap-4">
        <div class="flex items-center justify-between gap-4">
          <Label for="language">{{ t('language') }}</Label>
          <Select v-model="locale">
            <SelectTrigger id="language" class="w-36"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="en">English</SelectItem>
              <SelectItem value="de">Deutsch</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="flex items-center justify-between gap-4">
          <Label for="theme">{{ t('theme') }}</Label>
          <Select v-model="themeChoice">
            <SelectTrigger id="theme" class="w-36"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="auto">{{ t('system') }}</SelectItem>
              <SelectItem value="light">{{ t('light') }}</SelectItem>
              <SelectItem value="dark">{{ t('dark') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </CardContent>
    </Card>
    <PasswordCard />
    <PasskeysCard />
    <Card>
      <CardHeader>
        <CardTitle>{{ t('deleteAccount') }}</CardTitle>
        <CardDescription>{{ t('deleteAccountText') }}</CardDescription>
      </CardHeader>
      <CardContent
        ><Button variant="destructive" @click="askToDelete">{{ t('deleteAccount') }}</Button></CardContent
      >
    </Card>
    <VersionInfo class="px-4" />
  </div>
  <Dialog v-model:open="deleting">
    <DialogContent>
      <form class="grid gap-4" @submit.prevent="deleteAccount">
        <DialogHeader>
          <DialogTitle>{{ t('deleteAccount') }}</DialogTitle>
          <DialogDescription>{{ t('deleteAccountText') }}</DialogDescription>
        </DialogHeader>
        <div class="grid gap-2">
          <Label for="confirmation">{{ t('password') }}</Label>
          <Input id="confirmation" v-model="confirmation" type="password" required autocomplete="current-password" />
        </div>
        <DialogFooter
          ><Button type="submit" variant="destructive" :disabled="busy">{{ t('deleteAccount') }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
</template>
