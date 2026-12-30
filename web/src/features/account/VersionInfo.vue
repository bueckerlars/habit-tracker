<script setup lang="ts">
import { ref, watch } from 'vue'
import { api } from '@/lib/api'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'

const info = ref<{ version: string; update: string }>()
// Installed apps stay open for days, so look again every day.
watch(
  today,
  async () => {
    info.value = await api('GET', '/version')
  },
  { immediate: true },
)
</script>

<template>
  <p v-if="info" class="flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
    {{ info.version }}
    <a
      v-if="info.update"
      href="https://github.com/bueckerlars/habit-tracker/releases/latest"
      target="_blank"
      rel="noreferrer"
      class="flex items-center gap-1.5 rounded-sm font-medium text-foreground outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring"
      ><span class="size-1.5 rounded-full bg-green-600 dark:bg-green-500" /> {{ t('updateAvailable', info.update) }}</a
    >
  </p>
</template>
