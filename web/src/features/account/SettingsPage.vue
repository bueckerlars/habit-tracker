<script setup lang="ts">
import { Archive, ChevronRight, LogOut } from '@lucide/vue'
import { ref } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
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
import { api, loadSession, logout } from '@/lib/api'
import { locale, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import { theme } from '@/lib/theme'
import PasskeysCard from './PasskeysCard.vue'
import ProfileCard from './ProfileCard.vue'
import VersionInfo from './VersionInfo.vue'

const themeChoice = theme.store
const current = ref('')
const next = ref('')
const deleting = ref(false)
const confirmation = ref('')

async function changePassword() {
  await api('PUT', '/me/password', { current: current.value, new: next.value })
  current.value = next.value = ''
  toast.success(t('passwordChanged'))
}
async function deleteAccount() {
  await api('DELETE', '/me', { password: confirmation.value })
  await loadSession()
}
</script>

<template>
  <PageHeader :title="t('settings')" :subtitle="session.user?.username">
    <Button variant="outline" size="lg" @click="logout"><LogOut /> {{ t('logout') }}</Button>
  </PageHeader>
  <div class="grid max-w-xl gap-4">
    <Button variant="outline" size="lg" as-child class="justify-start md:hidden">
      <RouterLink to="/archive"><Archive /> {{ t('archive') }} <ChevronRight class="ml-auto" /></RouterLink>
    </Button>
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
    <Card>
      <CardHeader
        ><CardTitle>{{ t('changePassword') }}</CardTitle></CardHeader
      >
      <CardContent>
        <form class="grid gap-4" @submit.prevent="changePassword">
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
          <Button type="submit" class="justify-self-start">{{ t('changePassword') }}</Button>
        </form>
      </CardContent>
    </Card>
    <PasskeysCard />
    <Card>
      <CardHeader>
        <CardTitle>{{ t('deleteAccount') }}</CardTitle>
        <CardDescription>{{ t('deleteAccountText') }}</CardDescription>
      </CardHeader>
      <CardContent
        ><Button variant="destructive" @click="deleting = true">{{ t('deleteAccount') }}</Button></CardContent
      >
    </Card>
    <VersionInfo class="px-1 md:hidden" />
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
          ><Button type="submit" variant="destructive">{{ t('deleteAccount') }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
</template>
