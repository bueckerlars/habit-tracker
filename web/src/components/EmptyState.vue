<script setup lang="ts">
defineProps<{ title: string; text: string }>()
</script>

<template>
  <div class="flex flex-col items-center rounded-xl border border-dashed px-6 py-16 text-center">
    <h2 class="font-medium">{{ title }}</h2>
    <p class="mt-1 mb-4 max-w-sm text-sm text-muted-foreground">{{ text }}</p>
    <slot />
  </div>
</template>
