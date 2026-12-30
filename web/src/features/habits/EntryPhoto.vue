<script setup lang="ts">
import { Camera } from '@lucide/vue'
import { ref } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { t } from '@/lib/i18n'
import PhotoButton from './PhotoButton.vue'

const props = defineProps<{
  /** API path of the entry. */
  path: string
  /** Address of the photo or empty. */
  photo: string
  mine: boolean
  archived: boolean
  /** A prop, because an emit is lost if the dialog closes while the request runs. Works with @changed. */
  onChanged: () => unknown
}>()

const removing = ref(false)
async function remove() {
  await api('DELETE', `${props.path}/photo`)
  props.onChanged()
}
</script>

<template>
  <div v-if="photo || (mine && !archived)" class="grid gap-2">
    <a
      v-if="photo"
      :href="photo"
      target="_blank"
      class="rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
    >
      <img :src="photo" :alt="t('photo')" class="max-h-80 w-full rounded-lg bg-muted object-contain" />
    </a>
    <div v-if="mine" class="flex flex-wrap gap-2">
      <PhotoButton v-if="!archived" :path="path" :replaces="!!photo" @changed="onChanged"
        ><Camera /> {{ t(photo ? 'replacePhoto' : 'addPhoto') }}</PhotoButton
      >
      <Button v-if="photo" type="button" variant="ghost" @click="removing = true">{{ t('removePhoto') }}</Button>
    </div>
    <ConfirmDialog
      v-model:open="removing"
      :title="t('removePhotoTitle')"
      :text="t('removePhotoText')"
      :action="t('remove')"
      @confirm="remove"
    />
  </div>
</template>
