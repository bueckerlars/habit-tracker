<script setup lang="ts">
import { Plus, Trash2 } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import { toast } from 'vue-sonner'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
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
import { api } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { locale, t } from '@/lib/i18n'
import { addPasskey, passkeysSupported } from '@/lib/passkeys'
import type { Passkey } from '@/lib/types'

const passkeys = ref<Passkey[]>()
const adding = ref(false)
const name = ref('')
const password = ref('')
const target = ref<Passkey>()
const deleting = ref(false)

const [failed, load] = useLoad(async () => {
  passkeys.value = await api('GET', '/me/passkeys')
})
onMounted(load)

function open() {
  name.value = password.value = ''
  adding.value = true
}
const [busy, add] = useBusy(async () => {
  if (!(await addPasskey(name.value, password.value))) return
  adding.value = false
  toast.success(t('passkeyAdded'))
  await load()
})
function askToDelete(passkey: Passkey) {
  target.value = passkey
  deleting.value = true
}
async function remove() {
  try {
    await api('DELETE', `/me/passkeys/${target.value!.id}`)
  } finally {
    await load()
  }
}
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('passkeys') }}</CardTitle>
      <CardDescription>{{ t(passkeysSupported ? 'passkeysText' : 'passkeysUnsupported') }}</CardDescription>
      <CardAction v-if="passkeysSupported"
        ><Button variant="outline" @click="open"><Plus /> {{ t('add') }}</Button></CardAction
      >
    </CardHeader>
    <!-- Most people have none, so nothing holds their place while they load. -->
    <CardContent v-if="!passkeys && failed"><PageSkeleton failed @retry="load" /></CardContent>
    <CardContent v-else-if="passkeys?.length" class="grid gap-1">
      <div v-for="p in passkeys" :key="p.id" class="flex min-h-9 items-center gap-2">
        <span class="min-w-0 flex-1 truncate">{{ p.name }}</span>
        <span class="text-muted-foreground">{{ new Date(p.created_at * 1000).toLocaleDateString(locale) }}</span>
        <Button
          variant="ghost"
          size="icon"
          class="-mr-2"
          :aria-label="`${p.name}: ${t('delete')}`"
          @click="askToDelete(p)"
          ><Trash2
        /></Button>
      </div>
    </CardContent>
  </Card>
  <Dialog v-model:open="adding">
    <DialogContent>
      <form class="grid gap-4" @submit.prevent="add">
        <DialogHeader>
          <DialogTitle>{{ t('addPasskey') }}</DialogTitle>
          <DialogDescription>{{ t('addPasskeyText') }}</DialogDescription>
        </DialogHeader>
        <div class="grid gap-2">
          <Label for="passkey-name">{{ t('name') }}</Label>
          <Input
            id="passkey-name"
            v-model="name"
            required
            maxlength="50"
            autocomplete="off"
            :placeholder="t('passkeyNameHint')"
          />
        </div>
        <div class="grid gap-2">
          <Label for="passkey-password">{{ t('currentPassword') }}</Label>
          <Input id="passkey-password" v-model="password" type="password" required autocomplete="current-password" />
        </div>
        <DialogFooter
          ><Button type="submit" :disabled="busy">{{ t('add') }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
  <ConfirmDialog
    v-model:open="deleting"
    :title="`${t('deletePasskey')}: ${target?.name}`"
    :text="t('deletePasskeyText')"
    :action="t('delete')"
    @confirm="remove"
  />
</template>
