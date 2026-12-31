<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { api, ApiError } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { t } from '@/lib/i18n'
import type { Group } from '@/lib/types'

const path = `/join/${useRoute().params.token}`
const router = useRouter()
const group = ref<Group>()
const [failed, load] = useLoad(async () => {
  try {
    group.value = await api<Group>('GET', path)
  } catch (error) {
    if (error instanceof ApiError && error.message === 'invalid_link') router.replace('/groups')
    throw error
  }
})
onMounted(load)
const [busy, join] = useBusy(async () => {
  await api('POST', path)
  await router.replace(`/groups/${group.value!.id}`)
})
</script>

<template>
  <EmptyState v-if="group" :title="t('joinGroup', group.name)" :text="t('joinGroupText')">
    <div class="flex gap-2">
      <Button variant="outline" size="lg" as-child
        ><RouterLink to="/groups" replace>{{ t('cancel') }}</RouterLink></Button
      >
      <Button size="lg" :disabled="busy" @click="join">{{ t('join') }}</Button>
    </div>
  </EmptyState>
  <PageSkeleton v-else :rows="1" :failed="failed" @retry="load" />
</template>
