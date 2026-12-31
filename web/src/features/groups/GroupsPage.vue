<script setup lang="ts">
import { ChevronRight, Plus } from '@lucide/vue'
import { ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import NameDialog from '@/components/NameDialog.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { api } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { outdated } from '@/lib/changes'
import { t } from '@/lib/i18n'
import type { Group } from '@/lib/types'

const router = useRouter()
const groups = ref<Group[]>()
const creating = ref(false)
const [failed, load] = useLoad(async () => {
  groups.value = await api<Group[]>('GET', '/groups')
})
watch(outdated, load, { immediate: true })

const [busy, create] = useBusy(async (name: string) => {
  const group = await api<Group>('POST', '/groups', { name })
  await router.push(`/groups/${group.id}`)
})
</script>

<template>
  <PageHeader :title="t('groups')">
    <Button size="lg" @click="creating = true"><Plus /> {{ t('newGroup') }}</Button>
  </PageHeader>
  <PageSkeleton v-if="!groups" :failed="failed" @retry="load" />
  <EmptyState v-else-if="!groups.length" :title="t('noGroups')" :text="t('noGroupsText')">
    <Button size="lg" @click="creating = true"><Plus /> {{ t('newGroup') }}</Button>
  </EmptyState>
  <div class="grid gap-3 md:grid-cols-2">
    <RouterLink
      v-for="g in groups"
      :key="g.id"
      :to="`/groups/${g.id}`"
      class="min-w-0 rounded-xl outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      <Card class="transition-colors hover:bg-muted/50">
        <CardContent class="flex items-center gap-3">
          <div class="min-w-0 flex-1">
            <h2 class="truncate text-base font-medium">{{ g.name }}</h2>
            <p class="text-xs text-muted-foreground">{{ t('memberCount', g.member_count) }}</p>
          </div>
          <ChevronRight class="size-4 text-muted-foreground" />
        </CardContent>
      </Card>
    </RouterLink>
  </div>
  <NameDialog v-model:open="creating" :title="t('newGroup')" :action="t('create')" :busy="busy" @save="create" />
</template>
