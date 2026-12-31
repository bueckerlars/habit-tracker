<script setup lang="ts">
import { Plus, Trash2 } from '@lucide/vue'
import { onMounted, ref, useTemplateRef } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import CopyField from '@/components/CopyField.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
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
import { api, ApiError } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { hourText, locale, t } from '@/lib/i18n'
import type { ApiToken } from '@/lib/types'

const tokens = ref<ApiToken[]>()
const creating = ref(false)
const name = ref('')
const permission = ref<'read' | 'log'>('read')
const password = ref('')
const secret = ref('')
const showing = ref(false)
const opener = useTemplateRef('opener')
const target = ref<ApiToken>()
const revoking = ref(false)

const [failed, load] = useLoad(async () => {
  tokens.value = await api('GET', '/me/tokens')
})
onMounted(load)

function open() {
  name.value = password.value = ''
  permission.value = 'read'
  creating.value = true
}
// The button that opens the dialog waits as well, so a late answer cannot close one that was opened again.
const [busy, create] = useBusy(async () => {
  try {
    const { token } = await api<{ token: string }>('POST', '/me/tokens', {
      name: name.value,
      can_log: permission.value === 'log',
      password: password.value,
    })
    creating.value = false
    secret.value = token // even if the dialog was closed meanwhile: there is no other chance to see it
    showing.value = true
  } catch (error) {
    await load().catch(() => {}) // only the answer may have been lost, then there is a token to revoke
    throw error
  }
})
async function submit() {
  await create()
  await load() // no longer busy, or the button could not take the focus back
}
function askToRevoke(token: ApiToken) {
  target.value = token
  revoking.value = true
}
async function revoke() {
  try {
    await api('DELETE', `/me/tokens/${target.value!.id}`)
  } catch (error) {
    // Revoked on another device in the meantime.
    if (!(error instanceof ApiError) || error.message !== 'not_found') throw error
  } finally {
    await load()
  }
}
const permissionText = (canLog: boolean) => t(canLog ? 'tokenLog' : 'tokenRead')
const createdOn = (token: ApiToken) =>
  t('tokenCreatedOn', new Date(token.created_at * 1000).toLocaleDateString(locale.value))
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('apiTokens') }}</CardTitle>
      <CardDescription
        >{{ t('apiTokensText') }}
        <a
          href="https://github.com/bueckerlars/habit-tracker/blob/main/docs/API.md"
          target="_blank"
          rel="noreferrer"
          class="underline underline-offset-4"
          >{{ t('apiDocs') }}</a
        ></CardDescription
      >
      <CardAction
        ><Button ref="opener" variant="outline" :disabled="busy" @click="open"
          ><Plus /> {{ t('createToken') }}</Button
        ></CardAction
      >
    </CardHeader>
    <!-- Most people have none, so nothing holds their place while they load. -->
    <CardContent v-if="!tokens && failed"><PageSkeleton failed @retry="load" /></CardContent>
    <CardContent v-else-if="tokens?.length">
      <ul class="grid grid-cols-[minmax(0,1fr)] gap-3">
        <li v-for="token in tokens" :key="token.id" class="flex min-h-9 items-center gap-2">
          <div class="min-w-0 flex-1">
            <p class="truncate">{{ token.name }}</p>
            <p class="text-xs text-muted-foreground">{{ permissionText(token.can_log) }} · {{ createdOn(token) }}</p>
            <p class="text-xs text-muted-foreground">
              {{ token.last_used ? t('lastUsed', hourText(token.last_used)) : t('tokenUnused') }}
            </p>
          </div>
          <Button
            variant="ghost"
            size="icon"
            class="-mr-2"
            :aria-label="`${token.name}: ${t('revoke')}`"
            @click="askToRevoke(token)"
            ><Trash2
          /></Button>
        </li>
      </ul>
    </CardContent>
  </Card>
  <Dialog v-model:open="creating">
    <DialogContent class="max-h-[90dvh] overflow-y-auto">
      <form class="grid gap-4" @submit.prevent="submit">
        <DialogHeader>
          <DialogTitle>{{ t('createToken') }}</DialogTitle>
          <DialogDescription>{{ t('createTokenText') }}</DialogDescription>
        </DialogHeader>
        <div class="grid gap-2">
          <Label for="token-name">{{ t('name') }}</Label>
          <Input
            id="token-name"
            v-model="name"
            required
            maxlength="50"
            autocomplete="off"
            :placeholder="t('tokenNameHint')"
          />
        </div>
        <div class="grid gap-2">
          <Label for="token-permission">{{ t('permission') }}</Label>
          <Select v-model="permission">
            <SelectTrigger id="token-permission" class="w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="read">{{ t('tokenRead') }}</SelectItem>
              <SelectItem value="log">{{ t('tokenLog') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="grid gap-2">
          <Label for="token-password">{{ t('currentPassword') }}</Label>
          <Input id="token-password" v-model="password" type="password" required autocomplete="current-password" />
        </div>
        <DialogFooter
          ><Button type="submit" :disabled="busy">{{ t('createToken') }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
  <Dialog v-model:open="showing">
    <!-- A tap next to the dialog must not lose the token. It was opened by the first dialog, which is gone when it closes. -->
    <DialogContent @interact-outside.prevent @close-auto-focus.prevent="opener?.$el.focus()">
      <DialogHeader>
        <DialogTitle>{{ t('tokenCreated') }}</DialogTitle>
        <DialogDescription>{{ t('tokenOnce') }}</DialogDescription>
      </DialogHeader>
      <CopyField :value="secret" />
    </DialogContent>
  </Dialog>
  <ConfirmDialog
    v-model:open="revoking"
    :title="`${t('revokeToken')}: ${target?.name}`"
    :text="t('revokeTokenText')"
    :action="t('revoke')"
    @confirm="revoke"
  />
</template>
