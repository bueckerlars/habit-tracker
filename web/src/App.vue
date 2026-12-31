<script setup lang="ts">
import { Bell, CalendarCheck, ChartColumn, Images, Users } from '@lucide/vue'
import { useEventListener } from '@vueuse/core'
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Toaster } from '@/components/ui/sonner'
import UserMenu from '@/features/account/UserMenu.vue'
import VersionInfo from '@/features/account/VersionInfo.vue'
import { askingToLogOut, endSession, waiting } from '@/lib/changes'
import { followDay } from '@/lib/day'
import { locale, t } from '@/lib/i18n'
import { checkNews, hasNews } from '@/lib/news'
import { pushOn, syncPush } from '@/lib/push'
import { session } from '@/lib/session'
import { theme } from '@/lib/theme'

const route = useRoute()
const router = useRouter()

const links = computed(() => [
  { to: '/', icon: CalendarCheck, label: t('today'), active: /^\/($|habits|archive)/.test(route.path) },
  { to: '/stats', icon: ChartColumn, label: t('stats'), active: /^\/(stats|review)/.test(route.path) },
  { to: '/feed', icon: Images, label: t('feed'), active: route.path === '/feed' },
  { to: '/groups', icon: Users, label: t('groups'), active: route.path.startsWith('/groups') },
  { to: '/notifications', icon: Bell, label: t('news'), active: route.path === '/notifications', hint: hasNews.value },
])

// The notifications page reads the news itself.
function lookForNews() {
  if (session.user && route.path !== '/notifications' && !document.hidden) checkNews()
}
watch(() => [route.path, session.user?.id], lookForNews, { immediate: true })

/** Changes with the page, but not between the sections of the settings. Empty until the first page is known. */
const page = computed(() =>
  route.matched.length ? (route.path.startsWith('/settings') ? '/settings' : route.path) : '',
)

const main = useTemplateRef('main')

// Screen readers stay on the old control unless the new heading takes focus.
let focusWait: MutationObserver | undefined
watch(page, async (_, before) => {
  focusWait?.disconnect()
  if (!before) return // the browser starts at the top on its own
  await nextTick()
  const content = main.value
  if (!content) return
  /** False while the heading is not there, because the page is still loading. */
  const place = () => {
    // Someone was faster and is already in the page or in a dialog.
    if (content.contains(document.activeElement) || document.querySelector('[role="dialog"], [role="alertdialog"]'))
      return true
    const heading = content.querySelector('h1')
    if (!heading) return false
    heading.tabIndex = -1
    heading.classList.add('outline-none')
    heading.focus({ preventScroll: true })
    return true
  }
  if (place()) return
  focusWait = new MutationObserver(() => {
    if (place()) focusWait?.disconnect()
  })
  focusWait.observe(content, { childList: true, subtree: true })
})
useEventListener(document, 'visibilitychange', lookForNews)

// Only the new page fades: the old one would stay for a moment and take taps that are meant for the new one.
watch(
  page,
  (_, before) => {
    if (before && !matchMedia('(prefers-reduced-motion: reduce)').matches)
      main.value?.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 140, easing: 'ease' })
  },
  { flush: 'post' },
)

followDay()
watch([() => session.user?.id, pushOn, locale], syncPush, { immediate: true })

// Session ended elsewhere, for example by a password change.
watch(
  () => session.user,
  (user) => {
    if (!user && !route.meta.public) router.push({ path: '/login', query: { next: route.fullPath } })
  },
)
// Someone else logged in from another tab: nothing of the first person may stay on the screen.
watch(
  () => session.user?.id,
  (id, old) => {
    if (id && old) location.reload()
  },
)
</script>

<template>
  <div v-if="session.user && !route.meta.public && !route.meta.fullscreen" class="min-h-dvh md:pl-56">
    <aside class="fixed inset-y-0 left-0 hidden w-56 flex-col border-r bg-sidebar p-3 text-sidebar-foreground md:flex">
      <RouterLink
        to="/"
        class="mb-4 flex items-center gap-2.5 rounded-lg px-2.5 py-1.5 font-semibold outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        <img src="/icon.svg" alt="" class="size-7 rounded-md" /> Habit Tracker
      </RouterLink>
      <nav class="flex flex-col gap-1">
        <RouterLink
          v-for="link in links"
          :key="link.to"
          :to="link.to"
          class="flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-sm outline-none hover:bg-sidebar-accent focus-visible:ring-2 focus-visible:ring-ring"
          :class="link.active ? 'bg-sidebar-accent font-medium' : 'text-muted-foreground'"
          :aria-current="link.active ? 'page' : undefined"
        >
          <span class="relative"
            ><component :is="link.icon" class="size-4" /><span
              v-if="'hint' in link && link.hint"
              class="absolute -top-0.5 -right-1 size-2 rounded-full bg-primary"
              role="img"
              :aria-label="t('new')"
          /></span>
          {{ link.label }}
        </RouterLink>
      </nav>
      <div class="-mx-3 mt-auto grid min-w-0 gap-2 border-t border-sidebar-border px-3 pt-3">
        <UserMenu :user="session.user" />
        <VersionInfo class="justify-center" />
      </div>
    </aside>

    <main
      ref="main"
      class="mx-auto max-w-5xl px-4 pt-[max(1.25rem,env(safe-area-inset-top))] pb-[calc(5.5rem+env(safe-area-inset-bottom))] md:px-8 md:py-8"
    >
      <RouterView :key="page" />
    </main>

    <nav
      class="fixed inset-x-0 bottom-0 z-40 flex border-t bg-background/95 pb-[env(safe-area-inset-bottom)] backdrop-blur md:hidden"
    >
      <RouterLink
        v-for="link in links"
        :key="link.to"
        :to="link.to"
        class="flex min-w-0 flex-auto flex-col items-center gap-1 px-1 py-2.5 text-[11px]"
        :class="link.active ? 'font-medium' : 'text-muted-foreground'"
        :aria-current="link.active ? 'page' : undefined"
      >
        <span class="relative"
          ><component :is="link.icon" class="size-5" /><span
            v-if="'hint' in link && link.hint"
            class="absolute -top-0.5 -right-1 size-2 rounded-full bg-primary"
            role="img"
            :aria-label="t('new')"
        /></span>
        <span class="max-w-full truncate">{{ link.label }}</span>
      </RouterLink>
      <UserMenu :user="session.user" tab />
    </nav>
  </div>
  <RouterView v-else />
  <ConfirmDialog
    v-model:open="askingToLogOut"
    :title="t('logoutUnsent')"
    :text="t('logoutUnsentText', waiting.length)"
    :action="t('logout')"
    @confirm="endSession"
  />
  <Toaster position="top-center" :theme="theme === 'dark' ? 'dark' : 'light'" />
</template>
