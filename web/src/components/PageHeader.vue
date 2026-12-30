<script setup lang="ts">
import BackButton from './BackButton.vue'

/** `back` is the page above this one. */
defineProps<{ title: string; subtitle?: string; back?: string }>()
</script>

<template>
  <BackButton v-if="back" :to="back" />
  <header class="mb-6 flex items-start justify-between gap-3">
    <div class="min-w-0">
      <h1 class="text-2xl font-semibold tracking-tight wrap-break-word">{{ title }}</h1>
      <p v-if="subtitle" class="mt-0.5 text-sm text-muted-foreground">{{ subtitle }}</p>
    </div>
    <div class="flex shrink-0 items-center gap-2"><slot /></div>
  </header>
</template>
