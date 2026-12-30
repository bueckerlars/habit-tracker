<script setup lang="ts">
import { X } from '@lucide/vue'
import { useTemplateRef } from 'vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { enablePush, pushOn, pushProblem } from '@/lib/push'

/** HH:MM or empty. */
const time = defineModel<string>({ required: true })
const input = useTemplateRef('input')
const [busy, enable] = useBusy(enablePush)

function clear() {
  time.value = ''
  input.value?.$el.focus() // the button that had it goes away
}
</script>

<template>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-2">
    <Label for="reminder"
      >{{ t('reminder') }} <span class="font-normal text-muted-foreground">({{ t('optional') }})</span></Label
    >
    <div class="flex gap-2">
      <Input id="reminder" ref="input" v-model="time" type="time" class="w-36" aria-describedby="reminder-hint" />
      <Button
        v-if="time"
        type="button"
        variant="ghost"
        size="icon"
        :aria-label="t('removeReminder')"
        :title="t('removeReminder')"
        @click="clear"
        ><X
      /></Button>
    </div>
    <p id="reminder-hint" class="text-xs text-muted-foreground">{{ t('reminderHint') }}</p>
    <div v-if="time && !pushOn" class="flex items-center justify-between gap-3 rounded-lg border p-3 text-sm">
      <p>{{ t(pushProblem ?? 'pushOff') }}</p>
      <Button v-if="!pushProblem" type="button" variant="outline" :disabled="busy" @click="enable">{{
        t('turnOn')
      }}</Button>
    </div>
  </div>
</template>
