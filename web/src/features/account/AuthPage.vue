<script setup lang="ts">
import { KeyRound } from '@lucide/vue'
import { computed, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { localPath } from '@/lib/next'
import { loginWithPasskey, passkeysSupported } from '@/lib/passkeys'
import { session } from '@/lib/session'
import type { User } from '@/lib/types'

const route = useRoute()
const router = useRouter()
const username = ref('')
const password = ref('')

const mode = computed(() => route.path.slice(1) as 'login' | 'register' | 'reset')
const text = computed(() => {
  if (mode.value === 'login') return { title: t('loginTitle'), text: t('loginText'), action: t('login') }
  if (mode.value === 'reset') return { title: t('resetTitle'), text: t('resetText'), action: t('save') }
  return session.registration === 'setup'
    ? { title: t('setupTitle'), text: t('setupText'), action: t('register') }
    : { title: t('register'), text: t('registerText'), action: t('register') }
})

// Invite and reset tokens are in the fragment, which browsers do not send to the
// server, so they never show up in access logs.
const link = computed(() => new URLSearchParams(route.hash.slice(1)))

const [busy, submit] = useBusy(async () => {
  session.user = await api<User>('POST', `/${mode.value}`, {
    username: username.value,
    password: password.value,
    invite: link.value.get('invite') ?? undefined,
    token: link.value.get('token') ?? undefined,
  })
  if (session.registration === 'setup') session.registration = 'closed'
  await enter()
})
const [passkeyBusy, passkeyLogin] = useBusy(async () => {
  const user = await loginWithPasskey()
  if (!user) return
  session.user = user
  await enter()
})
const enter = () => router.replace(mode.value === 'reset' ? '/' : localPath(route.query.next))
</script>

<template>
  <main class="flex min-h-dvh flex-col items-center justify-center gap-6 bg-muted/40 p-4">
    <div class="flex items-center gap-2.5 text-lg font-semibold">
      <img src="/icon.svg" alt="" class="size-9 rounded-lg" /> Habit Tracker
    </div>
    <Card class="w-full max-w-sm">
      <CardHeader>
        <CardTitle class="text-xl"
          ><h1>{{ text.title }}</h1></CardTitle
        >
        <CardDescription>{{ text.text }}</CardDescription>
      </CardHeader>
      <CardContent>
        <form class="grid gap-4" @submit.prevent="submit">
          <div v-if="mode !== 'reset'" class="grid gap-2">
            <Label for="username">{{ t('username') }}</Label>
            <Input
              id="username"
              v-model="username"
              required
              autocomplete="username"
              autocapitalize="none"
              spellcheck="false"
              :pattern="mode === 'register' ? '[A-Za-z0-9._\\-]{2,30}' : undefined"
              :title="t('usernameHint')"
            />
            <p v-if="mode === 'register'" class="text-xs text-muted-foreground">{{ t('usernameHint') }}</p>
          </div>
          <div class="grid gap-2">
            <Label for="password">{{ t('password') }}</Label>
            <Input
              id="password"
              v-model="password"
              type="password"
              required
              :minlength="mode === 'login' ? undefined : 8"
              :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
            />
            <p v-if="mode !== 'login'" class="text-xs text-muted-foreground">{{ t('passwordHint') }}</p>
          </div>
          <Button type="submit" size="lg" :disabled="busy || passkeyBusy">{{ text.action }}</Button>
          <Button
            v-if="mode === 'login' && passkeysSupported"
            type="button"
            variant="outline"
            size="lg"
            :disabled="busy || passkeyBusy"
            @click="passkeyLogin"
            ><KeyRound /> {{ t('passkeyLogin') }}</Button
          >
        </form>
        <p
          v-if="mode === 'login' && session.registration === 'open'"
          class="mt-4 text-center text-sm text-muted-foreground"
        >
          {{ t('noAccount') }}
          <RouterLink
            :to="{ path: '/register', query: route.query, hash: route.hash }"
            class="text-foreground underline underline-offset-4"
            >{{ t('register') }}</RouterLink
          >
        </p>
        <p
          v-if="mode === 'register' && session.registration !== 'setup'"
          class="mt-4 text-center text-sm text-muted-foreground"
        >
          {{ t('haveAccount') }}
          <RouterLink
            :to="{ path: '/login', query: route.query, hash: route.hash }"
            class="text-foreground underline underline-offset-4"
            >{{ t('login') }}</RouterLink
          >
        </p>
      </CardContent>
    </Card>
  </main>
</template>
