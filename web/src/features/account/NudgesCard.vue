<script setup lang="ts">
import { Card, CardAction, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Switch } from '@/components/ui/switch'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { User } from '@/lib/types'

defineProps<{ user: User }>()
const [, change] = useBusy(async (on: boolean) => {
  session.user = await api<User>('PUT', '/me/nudges', { off: !on })
})
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('nudges') }}</CardTitle>
      <CardDescription id="nudges-text">{{ t('nudgesText') }}</CardDescription>
      <CardAction>
        <Switch
          :model-value="!user.nudges_off"
          :aria-label="t('nudges')"
          aria-describedby="nudges-text"
          @update:model-value="change"
        />
      </CardAction>
    </CardHeader>
  </Card>
</template>
