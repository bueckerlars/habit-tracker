<script setup lang="ts">
import { Archive, CalendarCheck, Images, Settings, ShieldCheck, Users } from '@lucide/vue'
import { useEventListener } from '@vueuse/core'
import { computed, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { Toaster } from '@/components/ui/sonner'
import UserMenu from '@/features/account/UserMenu.vue'
import VersionInfo from '@/features/account/VersionInfo.vue'
import { t } from '@/lib/i18n'
import { checkNews, hasNews } from '@/lib/news'
import { session } from '@/lib/session'
import { theme } from '@/lib/theme'

const route = useRoute()
const router = useRouter()

const links = computed(() => [
  { to: '/', icon: CalendarCheck, label: t('today'), active: route.path === '/' || route.path.startsWith('/habits') },
  { to: '/feed', icon: Images, label: t('feed'), active: route.path === '/feed', hint: hasNews.value },
  { to: '/groups', icon: Users, label: t('groups'), active: route.path.startsWith('/groups') },
  { to: '/archive', icon: Archive, label: t('archive'), active: route.path === '/archive' },
  ...(session.user?.is_admin
    ? [{ to: '/admin', icon: ShieldCheck, label: t('admin'), active: route.path === '/admin' }]
    : []),
])
// On desktop the settings are in the user menu. On phones the archive is on the settings page.
const mobileLinks = computed(() => [
  ...links.value.filter((link) => link.to !== '/archive'),
  { to: '/settings', icon: Settings, label: t('settings'), active: ['/settings', '/archive'].includes(route.path) },
])

// The feed reads the news itself.
function lookForNews() {
  if (session.user && route.path !== '/feed' && !document.hidden) checkNews()
}
watch(() => [route.path, session.user?.id], lookForNews, { immediate: true })
useEventListener(document, 'visibilitychange', lookForNews)

// Session ended elsewhere, for example by a password change.
watch(
  () => session.user,
  (user) => {
    if (!user && !route.meta.public) router.push({ path: '/login', query: { next: route.fullPath } })
  },
)
</script>

<template>
  <div v-if="session.user && !route.meta.public" class="min-h-dvh md:pl-56">
    <aside class="fixed inset-y-0 left-0 hidden w-56 flex-col border-r bg-sidebar p-3 text-sidebar-foreground md:flex">
      <div class="flex items-center gap-2 px-2 pt-1 pb-5 font-semibold">
        <img src="/icon.svg" alt="" class="size-7 rounded-md" /> Habit Tracker
      </div>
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
              :aria-label="t('news')"
          /></span>
          {{ link.label }}
        </RouterLink>
      </nav>
      <div class="mt-auto grid gap-2">
        <UserMenu :user="session.user" />
        <VersionInfo class="px-2" />
      </div>
    </aside>

    <main
      class="mx-auto max-w-5xl px-4 pt-[max(1.25rem,env(safe-area-inset-top))] pb-[calc(5.5rem+env(safe-area-inset-bottom))] md:px-8 md:py-8"
    >
      <RouterView :key="route.path" />
    </main>

    <nav
      class="fixed inset-x-0 bottom-0 z-40 flex border-t bg-background/95 pb-[env(safe-area-inset-bottom)] backdrop-blur md:hidden"
    >
      <RouterLink
        v-for="link in mobileLinks"
        :key="link.to"
        :to="link.to"
        class="flex min-w-0 flex-1 flex-col items-center gap-1 px-1 py-2.5 text-[11px]"
        :class="link.active ? 'font-medium' : 'text-muted-foreground'"
        :aria-current="link.active ? 'page' : undefined"
      >
        <span class="relative"
          ><component :is="link.icon" class="size-5" /><span
            v-if="'hint' in link && link.hint"
            class="absolute -top-0.5 -right-1 size-2 rounded-full bg-primary"
            role="img"
            :aria-label="t('news')"
        /></span>
        <span class="max-w-full truncate">{{ link.label }}</span>
      </RouterLink>
    </nav>
  </div>
  <RouterView v-else />
  <Toaster position="top-center" :theme="theme === 'dark' ? 'dark' : 'light'" />
</template>
