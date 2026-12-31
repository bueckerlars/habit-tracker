<script setup lang="ts">
import EmptyState from '@/components/EmptyState.vue'
import { Button } from '@/components/ui/button'
import { t } from '@/lib/i18n'

// Stands in for what is not there yet, see useLoad().
withDefaults(defineProps<{ rows?: number; failed?: boolean }>(), { rows: 3 })
defineEmits<{ retry: [] }>()
</script>

<template>
  <EmptyState v-if="failed" :title="t('loadFailed')" :text="t('loadFailedText')">
    <Button size="lg" @click="$emit('retry')">{{ t('retry') }}</Button>
  </EmptyState>
  <div v-else class="grid gap-4" role="status" aria-busy="true">
    <span class="sr-only">{{ t('loading') }}</span>
    <div v-for="n in rows" :key="n" class="h-24 rounded-xl bg-muted" />
  </div>
</template>
