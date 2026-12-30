<script setup lang="ts">
import { ArrowLeft } from '@lucide/vue'
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { t } from '@/lib/i18n'

/** Where to go when the page was opened directly. */
const props = defineProps<{ to: string }>()
const router = useRouter()
const back = () => (history.state?.back ? router.back() : router.push(props.to))
defineExpose({ back })
</script>

<template>
  <Button variant="ghost" class="mb-3 -ml-2.5" @click="back"><ArrowLeft /> {{ t('back') }}</Button>
</template>
