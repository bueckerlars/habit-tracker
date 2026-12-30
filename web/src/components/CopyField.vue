<script setup lang="ts">
import { Check, Copy } from '@lucide/vue'
import { useClipboard } from '@vueuse/core'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { t } from '@/lib/i18n'

defineProps<{ value: string }>()
// legacy: the clipboard API is missing on plain HTTP, for example in a home network
const { copy, copied } = useClipboard({ legacy: true })
</script>

<template>
  <div class="flex gap-2">
    <Input
      :model-value="value"
      readonly
      :aria-label="t('copy')"
      @focus="($event.target as HTMLInputElement).select()"
    />
    <Button variant="outline" @click="copy(value)">
      <component :is="copied ? Check : Copy" /> {{ copied ? t('copied') : t('copy') }}
    </Button>
  </div>
</template>
