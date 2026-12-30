<script setup lang="ts">
import { t } from '@/lib/i18n'
</script>

<!-- Explains the shades of a year grid, in the habit color around it. -->
<template>
  {{ t('less') }}
  <span class="size-3 rounded-[3px] bg-foreground/8" />
  <span
    v-for="o in [30, 52, 76, 100]"
    :key="o"
    class="size-3 rounded-[3px] bg-(--habit)"
    :style="{ opacity: `${o}%` }"
  />
  {{ t('moreScale') }}
</template>
