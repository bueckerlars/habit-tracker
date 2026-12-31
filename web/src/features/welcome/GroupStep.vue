<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import CopyField from '@/components/CopyField.vue'
import EmptyState from '@/components/EmptyState.vue'
import NameDialog from '@/components/NameDialog.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { api, ApiError } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { localPath } from '@/lib/next'
import { session } from '@/lib/session'
import type { Group, GroupDetail, User } from '@/lib/types'

/** `onFinish` ends the start and opens the given address. */
const props = defineProps<{ user: User; busy: boolean; onFinish: (to: string) => Promise<unknown> }>()

const requested = localPath(useRoute().query.next)
const joinPath = /^\/join\/[^/?#]+/.exec(requested)?.[0]
const invited = ref<Group>()
const checking = ref(!!joinPath)
// The requested page would only ask again about the group, or report the broken link again.
const settled = ref(false)
onMounted(async () => {
  if (!joinPath) return
  try {
    invited.value = await api<Group>('GET', joinPath)
    settled.value = true
  } catch (error) {
    settled.value = error instanceof ApiError && error.message === 'invalid_link'
    throw error
  } finally {
    checking.value = false
  }
})
const [joining, join] = useBusy(async () => {
  const group = await api<Group>('POST', joinPath!)
  await props.onFinish(`/groups/${group.id}`)
})

const own = ref<GroupDetail>()
const link = computed(() => `${location.origin}/join/${own.value?.join_token}`)
async function loadOwn() {
  const group = (await api<Group[]>('GET', '/groups')).find((g) => g.owner_id === props.user.id)
  if (group) own.value = await api<GroupDetail>('GET', `/groups/${group.id}`)
}
onMounted(loadOwn)
const naming = ref(false)
const [creating, create] = useBusy(async (name: string) => {
  await api('POST', '/groups', { name })
  naming.value = false
  await loadOwn()
})
</script>

<template>
  <EmptyState v-if="invited" :title="t('joinGroup', invited.name)" :text="t('joinGroupText')">
    <Button size="lg" :disabled="joining || busy" @click="join">{{ t('join') }}</Button>
  </EmptyState>
  <div v-else-if="own" class="grid grid-cols-[minmax(0,1fr)] gap-3">
    <p class="text-sm wrap-break-word">{{ t('welcomeGroupReady', own.name) }}</p>
    <CopyField :value="link" />
  </div>
  <PageSkeleton v-else-if="checking" :rows="1" />
  <div v-else class="grid justify-items-start gap-4">
    <p class="text-sm text-muted-foreground">{{ t('noGroupsText') }}</p>
    <Button variant="outline" size="lg" @click="naming = true"><Plus /> {{ t('newGroup') }}</Button>
  </div>

  <div
    v-if="user.is_admin && session.registration === 'closed'"
    class="grid justify-items-start gap-3 border-t pt-6 text-sm"
  >
    <p class="text-muted-foreground">{{ t('welcomeAdmin') }}</p>
    <Button variant="outline" :disabled="busy" @click="onFinish('/settings/registration')">{{
      t('toRegistration')
    }}</Button>
  </div>

  <div class="flex justify-end">
    <Button
      :variant="own && !invited ? 'default' : 'ghost'"
      size="lg"
      :disabled="busy || joining"
      @click="onFinish(settled ? '/' : requested)"
      >{{ own && !invited ? t('finish') : t('skip') }}</Button
    >
  </div>
  <NameDialog v-model:open="naming" :title="t('newGroup')" :action="t('create')" :busy="creating" @save="create" />
</template>
