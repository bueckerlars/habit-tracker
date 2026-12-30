<script setup lang="ts">
import { ref, useTemplateRef } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { toPhoto } from '@/lib/image'

// Picks a photo for one of my entries and uploads it.
const props = defineProps<{
  /** API path of the entry. */
  path: string
  /** Replacing a photo needs a confirmation. */
  replaces?: boolean
}>()
const emit = defineEmits<{ changed: [] }>()

const picker = useTemplateRef('picker')
const confirming = ref(false)
let file: File | undefined

function picked() {
  file = picker.value?.files?.[0]
  picker.value!.value = '' // so that the same file can be chosen again
  if (props.replaces && file) confirming.value = true
  else return upload()
}
const [busy, upload] = useBusy(async () => {
  if (!file) return
  await api('PUT', `${props.path}/photo`, { image: await toPhoto(file) })
  emit('changed')
})
</script>

<template>
  <div>
    <input ref="picker" type="file" accept="image/*" hidden :aria-label="t('photo')" @change="picked" />
    <Button type="button" variant="outline" :disabled="busy" @click="picker?.click()"><slot /></Button>
    <ConfirmDialog
      v-model:open="confirming"
      :title="t('replacePhotoTitle')"
      :text="t('replacePhotoText')"
      :action="t('replacePhoto')"
      @confirm="upload"
    />
  </div>
</template>
