<script setup lang="ts">
import { ArrowLeft } from '@lucide/vue'
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { localPath } from '@/lib/next'
import { session } from '@/lib/session'
import type { User } from '@/lib/types'
import GroupStep from './GroupStep.vue'
import HabitStep from './HabitStep.vue'
import ProfileStep from './ProfileStep.vue'

// The step is part of the address, so it survives a reload and the browser's back button works.
const steps = ['profile', 'habits', 'group']
const route = useRoute()
const router = useRouter()
const step = computed(() => Math.max(0, steps.indexOf(String(route.query.step))))
const last = computed(() => step.value === steps.length - 1)
const go = (to: number) => router.push({ query: { ...route.query, step: steps[to] } })
const next = () => go(step.value + 1)

const heading = useTemplateRef('heading')
watch(step, async () => {
  await nextTick()
  heading.value?.focus() // so that screen readers notice the new step
  scrollTo(0, 0)
})

const [busy, finish] = useBusy(async (to: string) => {
  try {
    session.user = await api<User>('POST', '/me/welcomed')
  } finally {
    // A failure must not trap anyone here; the start then appears again on the next visit.
    if (session.user) {
      session.user.welcomed = true
      await router.replace(to)
    }
  }
})
</script>

<template>
  <main
    v-if="session.user"
    class="mx-auto grid min-h-dvh max-w-lg grid-cols-[minmax(0,1fr)] content-start gap-6 px-4 pt-[max(1.25rem,env(safe-area-inset-top))] pb-[max(1.25rem,env(safe-area-inset-bottom))] md:py-16"
  >
    <div class="grid gap-3">
      <div class="flex min-h-9 items-center justify-between gap-3">
        <Button v-if="step" variant="ghost" class="-ml-2.5" @click="go(step - 1)"><ArrowLeft /> {{ t('back') }}</Button>
        <Button
          v-if="!last"
          variant="ghost"
          class="-mr-2.5 ml-auto text-muted-foreground"
          :disabled="busy"
          @click="finish(localPath(route.query.next))"
          >{{ t('skipWelcome') }}</Button
        >
      </div>
      <div class="flex gap-1.5" aria-hidden="true">
        <span
          v-for="(s, i) in steps"
          :key="s"
          class="h-1 flex-1 rounded-full"
          :class="i <= step ? 'bg-primary' : 'bg-muted'"
        />
      </div>
      <p class="text-sm text-muted-foreground">{{ t('stepOf', step + 1, steps.length) }}</p>
    </div>

    <header>
      <h1 ref="heading" tabindex="-1" class="text-2xl font-semibold tracking-tight wrap-break-word outline-none">
        {{ [t('welcomeTitle', session.user.username), t('welcomeHabits'), t('welcomeGroup')][step] }}
      </h1>
      <p v-if="!last" class="mt-1 text-sm text-muted-foreground">
        {{ step ? t('welcomeHabitsText') : t('welcomeProfileText') }}
      </p>
    </header>

    <ProfileStep v-if="step === 0" :user="session.user" @next="next" />
    <HabitStep v-else-if="step === 1" @next="next" />
    <GroupStep v-else :user="session.user" :busy="busy" @finish="finish" />
  </main>
</template>
