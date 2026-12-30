<script setup lang="ts">
import { Camera } from '@lucide/vue'
import { ref } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog'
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

const viewing = ref(false)
const removing = ref(false)
async function remove() {
  await api('DELETE', `${props.path}/photo`)
  props.onChanged()
}
</script>

<template>
  <div v-if="photo || (mine && !archived)" class="grid gap-2">
    <button
      v-if="photo"
      type="button"
      class="cursor-zoom-in rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
      @click="viewing = true"
    >
      <img :src="photo" :alt="t('photo')" class="max-h-80 w-full rounded-lg bg-muted object-contain" />
    </button>
    <Dialog v-model:open="viewing">
      <DialogContent class="p-2 sm:max-w-3xl" :aria-describedby="undefined">
        <DialogTitle class="sr-only">{{ t('photo') }}</DialogTitle>
        <img :src="photo" :alt="t('photo')" class="max-h-[85dvh] w-full rounded-lg object-contain" />
      </DialogContent>
    </Dialog>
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
