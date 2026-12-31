<script setup lang="ts">
import { LogOut } from '@lucide/vue'
import { nextTick, onMounted, ref, useTemplateRef } from 'vue'
import { toast } from 'vue-sonner'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { api, ApiError } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { hourText, t } from '@/lib/i18n'
import { syncPush } from '@/lib/push'
import type { Device } from '@/lib/types'

const devices = ref<Device[]>()
const target = ref<Device>() // none means all others
const confirming = ref(false)
const others = useTemplateRef('others')

const [failed, load] = useLoad(async () => {
  devices.value = await api('GET', '/me/sessions')
})
onMounted(load)

function ask(device?: Device) {
  target.value = device
  confirming.value = true
}
const [busy, send] = useBusy(async () => {
  try {
    await api('DELETE', target.value ? `/me/sessions/${target.value.id}` : '/me/sessions')
  } catch (error) {
    // The device logged out by itself in the meantime.
    if (!(error instanceof ApiError) || error.message !== 'not_found') throw error
  } finally {
    await load()
  }
  toast.success(t(target.value ? 'deviceLoggedOut' : 'othersLoggedOut'))
  if (!target.value) void syncPush() // this device has a new session
})
async function logOut() {
  await send()
  await nextTick() // until then the button is disabled and cannot take the focus
  others.value?.$el.focus() // the button that had it may be gone
}
const name = (d: Device) =>
  d.browser && d.system ? t('deviceOn', d.browser, d.system) : d.browser || d.system || t('unknownDevice')
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('devices') }}</CardTitle>
      <CardDescription>{{ t('devicesText') }}</CardDescription>
    </CardHeader>
    <CardContent v-if="devices" class="grid grid-cols-[minmax(0,1fr)] gap-3">
      <ul class="grid grid-cols-[minmax(0,1fr)] gap-3">
        <li v-for="d in devices" :key="d.id" class="flex min-h-9 items-center gap-2">
          <div class="min-w-0 flex-1">
            <p class="truncate">{{ name(d) }}</p>
            <p class="text-xs text-muted-foreground">
              {{ d.current ? t('thisDevice') : t('lastUsed', hourText(d.last_used)) }}
            </p>
          </div>
          <Button
            v-if="!d.current"
            variant="ghost"
            size="icon"
            class="-mr-2"
            :aria-label="`${name(d)}: ${t('logout')}`"
            :disabled="busy"
            @click="ask(d)"
            ><LogOut
          /></Button>
        </li>
      </ul>
      <!-- Always there, because sessions that are not listed can exist. -->
      <Button ref="others" variant="outline" class="justify-self-start" :disabled="busy" @click="ask()">{{
        t('logoutOthers')
      }}</Button>
    </CardContent>
    <CardContent v-else><PageSkeleton :rows="1" :failed="failed" @retry="load" /></CardContent>
  </Card>
  <ConfirmDialog
    v-model:open="confirming"
    :title="target ? `${t('logoutDevice')}: ${name(target)}` : t('logoutOthers')"
    :text="t(target ? 'logoutDeviceText' : 'logoutOthersText')"
    :action="t('logout')"
    @confirm="logOut"
  />
</template>
