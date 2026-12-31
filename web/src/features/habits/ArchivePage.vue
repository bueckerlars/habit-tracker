<script setup lang="ts">
import { ref, watch } from 'vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { api } from '@/lib/api'
import { outdated } from '@/lib/changes'
import { t } from '@/lib/i18n'
import type { Progress } from '@/lib/types'
import HabitCard from './HabitCard.vue'

const habits = ref<Progress[]>()
async function load() {
  habits.value = await api<Progress[]>('GET', '/habits?archived=1')
}
watch(outdated, load, { immediate: true })
</script>

<template>
  <PageHeader :title="t('archive')" back="/" />
  <PageSkeleton v-if="!habits" />
  <EmptyState v-else-if="!habits.length" :title="t('noArchive')" :text="t('noArchiveText')" />
  <div class="grid grid-cols-[minmax(0,1fr)] gap-4">
    <HabitCard v-for="habit in habits" :key="habit.id" :habit="habit" @reload="load" />
  </div>
</template>
