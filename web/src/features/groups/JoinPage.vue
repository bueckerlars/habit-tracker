<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { t } from '@/lib/i18n'
import type { Group } from '@/lib/types'

const path = `/join/${useRoute().params.token}`
const router = useRouter()
const group = ref<Group>()
onMounted(async () => {
  try {
    group.value = await api<Group>('GET', path)
  } catch (error) {
    router.push('/groups')
    throw error
  }
})
async function join() {
  await api('POST', path)
  router.push(`/groups/${group.value!.id}`)
}
</script>

<template>
  <EmptyState v-if="group" :title="t('joinGroup', group.name)" :text="t('joinGroupText')">
    <Button size="lg" @click="join">{{ t('join') }}</Button>
  </EmptyState>
</template>
