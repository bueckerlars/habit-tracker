<script setup lang="ts">
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { disablePush, enablePush, pushOn, pushProblem } from '@/lib/push'

const [busy, toggle] = useBusy((on: boolean) => (on ? enablePush() : disablePush()))
const [testing, test] = useBusy(async () => {
  await api('POST', '/me/push/test')
  toast.success(t('pushTestSent'))
})
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('push') }}</CardTitle>
      <CardDescription>{{ t('pushText') }}</CardDescription>
    </CardHeader>
    <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-4">
      <p v-if="pushProblem">{{ t(pushProblem) }}</p>
      <template v-else>
        <div class="flex items-center justify-between gap-4">
          <Label for="push" class="flex-1 py-1">{{ t('pushHere') }}</Label>
          <Switch id="push" :model-value="pushOn" :disabled="busy" @update:model-value="toggle" />
        </div>
        <Button v-if="pushOn" variant="outline" class="justify-self-start" :disabled="testing" @click="test">{{
          t('pushTest')
        }}</Button>
      </template>
    </CardContent>
  </Card>
</template>
