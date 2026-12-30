<script lang="ts">
// Outside of the component, so that leaving the page does not forget a running import.
const [importing, send] = useBusy((body: unknown) => api('POST', '/me/import', body))
</script>

<script setup lang="ts">
import { Download } from '@lucide/vue'
import { computed, nextTick, ref, shallowRef, useTemplateRef } from 'vue'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { api, ApiError, download } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import type { Progress } from '@/lib/types'

/** The part of an exported file that the preview needs. The server checks everything. */
interface DataFile {
  habits: {
    name: string
    emoji: string
    archived?: boolean
    entries?: Record<string, number>
    rules?: { kind?: string }[]
  }[]
}

const picker = useTemplateRef('picker')
const file = shallowRef<DataFile>()
const rows = ref<{ days: number; quit: boolean; exists: boolean; chosen: boolean }[]>([])
const chosen = computed(() => rows.value.filter((r) => r.chosen).length)

async function parse(blob: File): Promise<DataFile> {
  if (blob.size > 100_000_000) throw new ApiError('invalid_file')
  const data = await blob.text().then(JSON.parse).catch(() => null) // prettier-ignore
  if (data?.format !== 'habit-tracker') throw new ApiError('invalid_file')
  if (data.version > 2) throw new ApiError('newer_file')
  const valid = (h: DataFile['habits'][number] | null) => typeof h?.name === 'string' && typeof h.emoji === 'string'
  if (!Array.isArray(data.habits) || !data.habits.every(valid)) throw new ApiError('invalid_file')
  return data
}

const [reading, read] = useBusy(async () => {
  const blob = picker.value?.files?.[0]
  if (!blob) return
  file.value = undefined
  try {
    const data = await parse(blob)
    const lists = await Promise.all([api<Progress[]>('GET', '/habits'), api<Progress[]>('GET', '/habits?archived=1')])
    const names = new Set(lists.flat().map((h) => h.name))
    rows.value = data.habits.map((h) => {
      const exists = names.has(h.name.trim())
      const quit = h.rules?.[0]?.kind === 'quit'
      return { days: Object.keys(h.entries ?? {}).length, quit, exists, chosen: !exists }
    })
    file.value = data
  } finally {
    if (picker.value) picker.value.value = '' // so that the same file can be chosen again
  }
})

const chooser = useTemplateRef('chooser')
async function importChosen() {
  const count = chosen.value
  try {
    await send({ ...file.value, habits: file.value!.habits.filter((_, i) => rows.value[i]!.chosen) })
  } catch (error) {
    // It may have been saved. Choosing the file again shows what exists by now.
    if (error instanceof ApiError && ['offline', 'server_error'].includes(error.message)) file.value = undefined
    throw error
  }
  file.value = undefined
  toast.success(t('imported', count))
  await nextTick()
  chooser.value?.$el.focus() // the button that had it is gone
}
function chooseAll() {
  const all = chosen.value < rows.value.length
  for (const row of rows.value) row.chosen = all
}

const [downloading, save] = useBusy(async (kind: string) => {
  if (kind !== 'photos') return download(`/me/export/${kind}`, `habit-tracker-${today.value}.${kind}`)
  await api('GET', '/me/sessions') // reports an ended session, which a link would not
  // Too large for memory. As a download, an error does not replace the app.
  Object.assign(document.createElement('a'), { href: '/api/me/export/photos', download: '' }).click()
})
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('export') }}</CardTitle>
      <CardDescription>{{ t('exportText') }}</CardDescription>
    </CardHeader>
    <CardContent class="grid gap-4">
      <div
        v-for="[kind, title, text] in [
          ['json', t('exportJson'), t('exportJsonText')],
          ['csv', t('exportCsv'), t('exportCsvText')],
          ['photos', t('exportPhotos'), t('exportPhotosText')],
        ]"
        :key="kind"
        class="flex items-center gap-4"
      >
        <div class="min-w-0 flex-1">
          <p class="font-medium">{{ title }}</p>
          <p class="text-muted-foreground">{{ text }}</p>
        </div>
        <Button
          variant="outline"
          size="icon"
          :aria-label="`${t('download')}: ${title}`"
          :disabled="downloading"
          @click="save(kind!)"
          ><Download
        /></Button>
      </div>
    </CardContent>
  </Card>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('import') }}</CardTitle>
      <CardDescription>{{ t('importText') }}</CardDescription>
    </CardHeader>
    <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-4">
      <input ref="picker" type="file" accept=".json,application/json" hidden :aria-label="t('import')" @change="read" />
      <Button
        ref="chooser"
        variant="outline"
        class="justify-self-start"
        :disabled="reading || importing"
        @click="picker?.click()"
        >{{ t('chooseFile') }}</Button
      >
      <template v-if="file">
        <p v-if="!rows.length">{{ t('noHabitsInFile') }}</p>
        <Button
          v-if="rows.length > 1"
          variant="ghost"
          class="-mb-2 justify-self-end"
          :disabled="importing"
          @click="chooseAll"
          >{{ chosen < rows.length ? t('selectAll') : t('selectNone') }}</Button
        >
        <div v-for="(h, i) in file.habits" :key="i" class="flex items-center gap-3">
          <span class="w-6 shrink-0 overflow-hidden text-center text-lg" aria-hidden="true">{{ h.emoji }}</span>
          <Label :for="`import-${i}`" class="grid min-w-0 flex-1 gap-0.5 py-1">
            <span class="truncate">{{ h.name }}</span>
            <span class="font-normal text-muted-foreground">
              {{ t(rows[i]!.quit ? 'relapses' : 'loggedDays', rows[i]!.days) }}
              <template v-if="h.archived"> · {{ t('inArchive') }}</template>
              <template v-if="rows[i]!.exists"> · {{ t('alreadyExists') }}</template>
            </span>
          </Label>
          <Switch :id="`import-${i}`" v-model="rows[i]!.chosen" :disabled="importing" />
        </div>
        <Button v-if="rows.length" class="justify-self-start" :disabled="!chosen || importing" @click="importChosen">{{
          t('importHabits', chosen)
        }}</Button>
      </template>
    </CardContent>
  </Card>
</template>
