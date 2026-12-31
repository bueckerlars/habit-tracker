<script setup lang="ts">
import { t } from '@/lib/i18n'

withDefaults(defineProps<{ rows?: number }>(), { rows: 3 })
</script>

<template>
  <div class="grid gap-4" role="status" aria-busy="true">
    <span class="sr-only">{{ t('loading') }}</span>
    <div v-for="n in rows" :key="n" class="h-24 rounded-xl bg-muted" />
  </div>
</template>
