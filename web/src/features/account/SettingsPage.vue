<script setup lang="ts">
import { Bell, ChevronRight, Database, Info, KeyRound, LogOut, Palette, Trash2, UserPlus, Users } from '@lucide/vue'
import type { Component } from 'vue'
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import BackButton from '@/components/BackButton.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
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
import { forgetUser, logout } from '@/lib/changes'
import { locale, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import { theme } from '@/lib/theme'
import AdminSettings from './AdminSettings.vue'
import DevicesCard from './DevicesCard.vue'
import DataSettings from './DataSettings.vue'
import NudgesCard from './NudgesCard.vue'
import NotificationsCard from './NotificationsCard.vue'
import PasskeysCard from './PasskeysCard.vue'
import PasswordCard from './PasswordCard.vue'
import ProfileCard from './ProfileCard.vue'
import TokensCard from './TokensCard.vue'
import VersionInfo from './VersionInfo.vue'

// A list of sections with the open one next to it. Without the space for both, the list comes first.
type Section = 'profile' | 'appearance' | 'notifications' | 'security' | 'data' | 'registration' | 'users' | 'about'
interface Item {
  id: Section
  icon: Component
  /** Background of the icon. */
  color: string
}
const groups = computed<{ title?: string; items: Item[] }[]>(() => [
  {
    items: [
      { id: 'appearance', icon: Palette, color: 'bg-blue-600' },
      { id: 'notifications', icon: Bell, color: 'bg-red-600' },
      { id: 'security', icon: KeyRound, color: 'bg-zinc-500' },
      { id: 'data', icon: Database, color: 'bg-purple-600' },
    ],
  },
  ...(session.user?.is_admin
    ? [
        {
          title: t('admin'),
          items: [
            { id: 'registration' as const, icon: UserPlus, color: 'bg-green-600' },
            { id: 'users' as const, icon: Users, color: 'bg-orange-600' },
          ],
        },
      ]
    : []),
  { items: [{ id: 'about', icon: Info, color: 'bg-zinc-500' }] },
])

const route = useRoute()
const router = useRouter()
const chosen = computed(() => route.params.section as Section | '' | undefined)
const section = computed(() => chosen.value || 'profile')
watch(
  [section, groups],
  () => {
    const known = section.value === 'profile' || groups.value.some((g) => g.items.some((i) => i.id === section.value))
    if (!known) router.replace('/settings')
  },
  { immediate: true },
)

const themeChoice = theme.store
const deleting = ref(false)
const confirmation = ref('')

function askToDelete() {
  confirmation.value = ''
  deleting.value = true
}
const [busy, deleteAccount] = useBusy(async () => {
  await api('DELETE', '/me', { password: confirmation.value })
  await forgetUser()
  await loadSession()
})
</script>

<template>
  <div v-if="session.user" class="grid grid-cols-[minmax(0,1fr)] gap-8 lg:grid-cols-[15rem_minmax(0,1fr)]">
    <div :class="chosen && 'max-lg:hidden'">
      <h1 class="mb-6 text-2xl font-semibold tracking-tight">{{ t('settings') }}</h1>
      <nav :aria-label="t('settings')" class="grid gap-5">
        <RouterLink
          to="/settings/profile"
          class="flex items-center gap-3 rounded-xl bg-card p-3 ring-1 ring-foreground/10 outline-none focus-visible:ring-2 focus-visible:ring-ring lg:rounded-lg lg:p-2 lg:ring-0 lg:hover:bg-sidebar-accent"
          :class="section === 'profile' ? 'lg:bg-sidebar-accent' : 'lg:bg-transparent'"
          :aria-current="section === 'profile' ? 'page' : undefined"
        >
          <UserAvatar :user="session.user" class="size-12 text-base" />
          <span class="min-w-0 flex-1">
            <span class="block truncate font-medium">{{ session.user.username }}</span>
            <span class="block truncate text-xs text-muted-foreground">{{ t('profile') }}</span>
          </span>
          <ChevronRight class="size-4 shrink-0 text-muted-foreground lg:hidden" />
        </RouterLink>
        <div v-for="(g, i) in groups" :key="i">
          <h2 v-if="g.title" class="mb-1.5 px-3 text-xs font-medium text-muted-foreground lg:px-2">{{ g.title }}</h2>
          <div
            class="divide-y overflow-hidden rounded-xl bg-card ring-1 ring-foreground/10 lg:grid lg:gap-0.5 lg:divide-y-0 lg:overflow-visible lg:rounded-none lg:bg-transparent lg:ring-0"
          >
            <RouterLink
              v-for="item in g.items"
              :key="item.id"
              :to="`/settings/${item.id}`"
              class="flex items-center gap-3 px-3 py-2.5 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset lg:rounded-lg lg:px-2 lg:py-1.5 lg:hover:bg-sidebar-accent"
              :class="section === item.id && 'font-medium lg:bg-sidebar-accent'"
              :aria-current="section === item.id ? 'page' : undefined"
            >
              <span class="flex size-7 shrink-0 items-center justify-center rounded-md text-white" :class="item.color"
                ><component :is="item.icon" class="size-4"
              /></span>
              <span class="min-w-0 flex-1 truncate">{{ t(item.id) }}</span>
              <ChevronRight class="size-4 shrink-0 text-muted-foreground lg:hidden" />
            </RouterLink>
          </div>
        </div>
      </nav>
    </div>

    <section :aria-label="t(section)" class="max-w-2xl min-w-0" :class="!chosen && 'max-lg:hidden'">
      <BackButton to="/settings" class="lg:hidden" />
      <h2 class="mb-6 text-2xl font-semibold tracking-tight lg:text-xl lg:leading-8">{{ t(section) }}</h2>
      <div class="grid grid-cols-[minmax(0,1fr)] gap-4">
        <template v-if="section === 'profile'">
          <ProfileCard :user="session.user" />
          <Card class="py-0">
            <div class="divide-y">
              <button type="button" class="settings-action" @click="logout"><LogOut /> {{ t('logout') }}</button>
              <button type="button" class="settings-action text-destructive" @click="askToDelete">
                <Trash2 /> {{ t('deleteAccount') }}
              </button>
            </div>
          </Card>
        </template>
        <Card v-else-if="section === 'appearance'">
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
        <template v-else-if="section === 'notifications'">
          <NotificationsCard />
          <NudgesCard :user="session.user" />
        </template>
        <template v-else-if="section === 'security'">
          <PasswordCard />
          <PasskeysCard />
          <DevicesCard />
          <TokensCard />
        </template>
        <DataSettings v-else-if="section === 'data'" />
        <AdminSettings
          v-else-if="session.user.is_admin && (section === 'registration' || section === 'users')"
          :section="section"
        />
        <Card v-else-if="section === 'about'">
          <CardContent class="grid gap-4">
            <div class="flex items-center gap-3">
              <img src="/icon.svg" alt="" class="size-12 rounded-xl" />
              <div class="min-w-0">
                <p class="font-medium">Habit Tracker</p>
                <VersionInfo />
              </div>
            </div>
            <Button variant="outline" as-child class="justify-self-start"
              ><a href="https://github.com/bueckerlars/habit-tracker" target="_blank" rel="noreferrer">{{
                t('sourceCode')
              }}</a></Button
            >
          </CardContent>
        </Card>
      </div>
    </section>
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

<style scoped>
@reference '../../style.css';
.settings-action {
  @apply flex w-full items-center gap-3 px-4 py-3 text-left font-medium outline-none hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset;
}
.settings-action :deep(svg) {
  @apply size-4;
}
</style>
