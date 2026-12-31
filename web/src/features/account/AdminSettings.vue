<script setup lang="ts">
import { KeyRound, MoreVertical, Plus, ShieldCheck, ShieldOff, Trash2 } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import CopyField from '@/components/CopyField.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { api, loadSession } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { locale, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Registration, User } from '@/lib/types'

defineProps<{ section: 'registration' | 'users' }>()
const router = useRouter()
const data = ref<{ registration: Registration; users: User[]; invites: { id: number; expires_at: number }[] }>()
const link = ref({ open: false, title: '', text: '', url: '' })

// One confirmation dialog for all destructive actions on this page.
const confirming = ref(false)
const question = ref({ title: '', text: '', action: '', run: async () => {} })
function ask(title: string, text: string, action: string, run: () => Promise<void>) {
  question.value = { title, text, action, run }
  confirming.value = true
}

const [failed, load] = useLoad(async () => {
  data.value = await api('GET', '/admin')
})
onMounted(load)

async function change(method: string, path: string, body?: unknown) {
  try {
    await api(method, `/admin${path}`, body)
  } finally {
    await load()
  }
}
const [inviting, invite] = useBusy(async () => {
  const { token } = await api<{ token: string }>('POST', '/admin/invites')
  link.value = {
    open: true,
    title: t('newInvite'),
    text: t('invitesText'),
    url: `${location.origin}/register#invite=${token}`,
  }
  await load()
})
async function reset(user: User) {
  const { token } = await api<{ token: string }>('POST', `/admin/users/${user.id}/reset`)
  link.value = {
    open: true,
    title: `${t('resetLink')}: ${user.username}`,
    text: t('resetLinkText'),
    url: `${location.origin}/reset#token=${token}`,
  }
}
// Changing my own account can end the session or my admin rights.
async function changeUser(user: User, method: string, path: string, body?: unknown) {
  await api(method, `/admin/users/${user.id}${path}`, body)
  if (user.id === session.user?.id) {
    await router.push('/')
    await loadSession()
  } else {
    await load()
  }
}
</script>

<template>
  <div v-if="data" class="grid gap-4">
    <Card v-if="section === 'registration'">
      <CardContent class="grid gap-2">
        <div class="flex items-center justify-between gap-4">
          <span class="font-medium">{{ t('registrationText') }}</span>
          <Select :model-value="data.registration" @update:model-value="change('PUT', '/mode', { mode: $event })">
            <SelectTrigger class="w-40 shrink-0" :aria-label="t('registration')"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="m in ['closed', 'invite', 'open'] as const" :key="m" :value="m">{{ t(m) }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <p class="text-muted-foreground">
          {{
            t(data.registration === 'open' ? 'openText' : data.registration === 'invite' ? 'inviteText' : 'closedText')
          }}
        </p>
      </CardContent>
    </Card>
    <Card v-if="section === 'registration' && data.registration === 'invite'">
      <CardHeader>
        <CardTitle>{{ t('invites') }}</CardTitle>
        <CardDescription>{{ t('invitesText') }}</CardDescription>
        <CardAction
          ><Button variant="outline" :disabled="inviting" @click="invite"
            ><Plus /> {{ t('newInvite') }}</Button
          ></CardAction
        >
      </CardHeader>
      <CardContent class="grid gap-1">
        <p v-if="!data.invites.length" class="text-muted-foreground">{{ t('noInvites') }}</p>
        <div v-for="i in data.invites" :key="i.id" class="flex items-center justify-between gap-2">
          <span>#{{ i.id }} · {{ t('expires', new Date(i.expires_at * 1000).toLocaleDateString(locale)) }}</span>
          <Button
            variant="ghost"
            class="-mr-2.5"
            @click="
              ask(t('revokeInvite'), t('revokeInviteText'), t('revoke'), () => change('DELETE', `/invites/${i.id}`))
            "
            >{{ t('revoke') }}</Button
          >
        </div>
      </CardContent>
    </Card>
    <Card v-if="section === 'users'">
      <CardContent class="grid gap-1">
        <div v-for="u in data.users" :key="u.id" class="flex min-h-9 items-center gap-2">
          <UserAvatar :user="u" />
          <span class="min-w-0 flex-1 truncate"
            >{{ u.username }}
            <span v-if="u.id === session.user?.id" class="text-muted-foreground">({{ t('you') }})</span></span
          >
          <Badge v-if="u.is_admin" variant="secondary">Admin</Badge>
          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <Button variant="ghost" size="icon" class="-mr-2" :aria-label="`${u.username}: ${t('more')}`"
                ><MoreVertical
              /></Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="w-60">
              <DropdownMenuItem @select="reset(u)"><KeyRound /> {{ t('resetLink') }}</DropdownMenuItem>
              <DropdownMenuItem
                v-if="u.is_admin"
                @select="
                  ask(`${t('removeAdmin')}: ${u.username}`, t('removeAdminText'), t('remove'), () =>
                    changeUser(u, 'PUT', '/admin', { admin: false }),
                  )
                "
                ><ShieldOff /> {{ t('removeAdmin') }}</DropdownMenuItem
              >
              <DropdownMenuItem v-else @select="changeUser(u, 'PUT', '/admin', { admin: true })"
                ><ShieldCheck /> {{ t('makeAdmin') }}</DropdownMenuItem
              >
              <DropdownMenuSeparator />
              <DropdownMenuItem
                variant="destructive"
                @select="
                  ask(`${t('deleteUser')}: ${u.username}`, t('deleteUserText'), t('delete'), () =>
                    changeUser(u, 'DELETE', ''),
                  )
                "
                ><Trash2 /> {{ t('deleteUser') }}</DropdownMenuItem
              >
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </CardContent>
    </Card>
  </div>
  <PageSkeleton v-else :rows="1" :failed="failed" @retry="load" />
  <Dialog v-model:open="link.open">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>{{ link.title }}</DialogTitle>
        <DialogDescription>{{ link.text }} {{ t('linkOnce') }}</DialogDescription>
      </DialogHeader>
      <CopyField :value="link.url" />
    </DialogContent>
  </Dialog>
  <ConfirmDialog
    v-model:open="confirming"
    :title="question.title"
    :text="question.text"
    :action="question.action"
    @confirm="question.run()"
  />
</template>
