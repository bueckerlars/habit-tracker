<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import type { Group } from '@/lib/types'

const path = `/join/${useRoute().params.token}`
const router = useRouter()
const group = ref<Group>()
onMounted(async () => {
  try {
    group.value = await api<Group>('GET', path)
  } catch (error) {
    router.replace('/groups')
    throw error
  }
})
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
</template>
