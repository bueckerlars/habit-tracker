<script setup lang="ts">
import { Download, Share } from '@lucide/vue'
import { computed, ref, useTemplateRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import YearGrid from '@/features/habits/YearGrid.vue'
import { shareDays, shareText } from '@/features/habits/format'
import { api, ApiError, saveFile } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { outdated } from '@/lib/changes'
import { today } from '@/lib/clock'
import { amountText, locale, t } from '@/lib/i18n'
import { theme } from '@/lib/theme'
import type { Review } from '@/lib/types'
import { cleanDays, highlights } from './highlights'
import { drawReview } from './image'

const router = useRouter()
const year = Number(useRoute().params.year)
const review = ref<Review>()
const missing = ref(false)
const [failed, load] = useLoad(async () => {
  try {
    review.value = await api<Review>('GET', `/review/${year}`)
  } catch (error) {
    if (!(error instanceof ApiError) || error.message !== 'not_found') throw error
    missing.value = true // in the future or long ago
  }
})
watch([today, outdated], load, { immediate: true })

const over = computed(() => today.value > `${year}-12-31`)
const years = computed(() => {
  const last = Number(today.value.slice(0, 4))
  const first = Math.min(review.value?.first_year ?? year, year)
  return Array.from({ length: last - first + 1 }, (_, i) => String(last - i))
})
const empty = computed(() => missing.value || (review.value && !review.value.active_days && !review.value.clean.length))
const stats = computed(() => {
  const r = review.value
  if (!r) return []
  const totals = [
    { label: t('activeDays', r.active_days), value: amountText(r.active_days) },
    { label: t('timesDone', r.done), value: amountText(r.done) },
  ]
  return [...(r.active_days ? totals : []), ...highlights(r), ...cleanDays(r)]
})

const canvas = useTemplateRef('canvas')
const names = ref(false)
const drawn = ref(false) // what is shown is what was chosen
watch(
  [canvas, review, names, theme, locale, today],
  async () => {
    if (!canvas.value || !review.value) return
    drawn.value = false
    if (await drawReview(canvas.value, review.value, year, today.value, names.value)) drawn.value = true
  },
  { flush: 'post' },
)

const fileName = `habit-tracker-${year}.png`
const canShare = !!navigator.canShare?.({ files: [new File([], fileName, { type: 'image/png' })] })
const [busy, shareImage] = useBusy(async () => {
  const blob = await new Promise<Blob | null>((resolve) => canvas.value!.toBlob(resolve, 'image/png'))
  if (!blob) throw new Error('The browser could not create the image')
  if (!canShare) return saveFile(blob, fileName)
  try {
    await navigator.share({ files: [new File([blob], fileName, { type: 'image/png' })] })
  } catch (error) {
    if ((error as Error).name !== 'AbortError') saveFile(blob, fileName) // closed on purpose, or it does not work here
  }
})
</script>

<template>
  <PageHeader :title="t('reviewTitle', year, over)" back="/stats">
    <Select v-if="review" :model-value="String(year)" @update:model-value="router.push(`/review/${$event}`)">
      <SelectTrigger :aria-label="t('year')"><SelectValue /></SelectTrigger>
      <SelectContent>
        <SelectItem v-for="y in years" :key="y" :value="y">{{ y }}</SelectItem>
      </SelectContent>
    </Select>
  </PageHeader>
  <EmptyState v-if="empty" :title="t('noReview', year)" :text="t('noReviewText')" />
  <div v-else-if="review" class="grid grid-cols-[minmax(0,1fr)] gap-6">
    <dl class="grid grid-cols-2 gap-3 md:grid-cols-3">
      <Card v-for="(s, i) in stats" :key="i" size="sm">
        <CardContent>
          <dt class="text-xs text-muted-foreground">{{ s.label }}</dt>
          <dd class="mt-1 text-xl font-semibold wrap-break-word">{{ s.value }}</dd>
          <dd v-if="'habit' in s" class="mt-0.5 text-sm wrap-break-word">{{ s.habit }}</dd>
        </CardContent>
      </Card>
    </dl>
    <Card>
      <CardHeader>
        <CardTitle
          ><h2>{{ t(review.active_days ? 'allHabits' : 'cleanTotal') }}</h2></CardTitle
        >
      </CardHeader>
      <CardContent
        ><YearGrid
          :days="shareDays(review.days)"
          :breaks="[]"
          :label="review.active_days ? undefined : t('cleanTotal')"
          color="green"
          :year="year"
          :text="(day) => shareText(review!.days[day])"
      /></CardContent>
    </Card>
    <Card>
      <CardHeader>
        <CardTitle
          ><h2>{{ t('reviewImage') }}</h2></CardTitle
        >
        <CardDescription>{{ t('reviewImageText') }}</CardDescription>
      </CardHeader>
      <CardContent class="grid grid-cols-[minmax(0,1fr)] items-start gap-4 md:grid-cols-2 md:gap-8">
        <canvas
          ref="canvas"
          role="img"
          :aria-label="t('reviewImageLabel')"
          width="1080"
          height="1350"
          class="habit-green w-full max-w-md rounded-lg border"
        />
        <div class="grid gap-4">
          <div class="flex items-center justify-between gap-4">
            <Label for="names" class="flex-1 py-1">{{ t('showHabitNames') }}</Label>
            <Switch id="names" v-model="names" />
          </div>
          <Button class="justify-self-start" :disabled="busy || !drawn" @click="shareImage">
            <component :is="canShare ? Share : Download" /> {{ t(canShare ? 'share' : 'saveImage') }}
          </Button>
        </div>
      </CardContent>
    </Card>
  </div>
  <PageSkeleton v-else :failed="failed" @retry="load" />
</template>
