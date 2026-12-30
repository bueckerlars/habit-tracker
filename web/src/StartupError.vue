<script setup lang="ts">
import EmptyState from '@/components/EmptyState.vue'
import { Button } from '@/components/ui/button'
import { errorText, t } from '@/lib/i18n'

defineProps<{ code: string }>()
const retry = () => location.reload()
</script>

<template>
  <main class="mx-auto flex min-h-dvh max-w-lg flex-col justify-center p-4">
    <EmptyState title="Habit Tracker" :text="errorText(code)">
      <Button size="lg" @click="retry">{{ t('retry') }}</Button>
    </EmptyState>
  </main>
</template>
