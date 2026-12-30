import { watch } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import AuthPage from './features/account/AuthPage.vue'
import SettingsPage from './features/account/SettingsPage.vue'
import FeedPage from './features/groups/FeedPage.vue'
import GroupPage from './features/groups/GroupPage.vue'
import GroupsPage from './features/groups/GroupsPage.vue'
import JoinPage from './features/groups/JoinPage.vue'
import ArchivePage from './features/habits/ArchivePage.vue'
import HabitPage from './features/habits/HabitPage.vue'
import StatsPage from './features/habits/StatsPage.vue'
import TodayPage from './features/habits/TodayPage.vue'
import NotificationsPage from './features/groups/NotificationsPage.vue'
import ReviewPage from './features/review/ReviewPage.vue'
import { locale, t } from './lib/i18n'
import { localPath } from './lib/next'
import { session } from './lib/session'

export const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: (_to, _from, saved) => saved ?? { top: 0 },
  routes: [
    { path: '/', component: TodayPage },
    { path: '/habits/:id', component: HabitPage },
    { path: '/archive', component: ArchivePage },
    { path: '/stats', component: StatsPage },
    { path: '/review/:year(\\d{4})', component: ReviewPage },
    { path: '/feed', component: FeedPage },
    { path: '/notifications', component: NotificationsPage },
    { path: '/groups', component: GroupsPage },
    { path: '/groups/:id', component: GroupPage },
    { path: '/groups/:group/habits/:id/:user', component: HabitPage },
    { path: '/join/:token', component: JoinPage },
    { path: '/settings/:section?', component: SettingsPage },
    { path: '/admin', redirect: '/settings/registration' },
    { path: '/welcome', component: () => import('./features/welcome/WelcomePage.vue'), meta: { fullscreen: true } },
    { path: '/login', component: AuthPage, meta: { public: true } },
    { path: '/register', component: AuthPage, meta: { public: true } },
    { path: '/reset', component: AuthPage, meta: { public: true } },
    { path: '/:rest(.*)', redirect: '/' },
  ],
})

router.beforeEach((to) => {
  const { user } = session
  const query = to.meta.public || to.path === '/' ? {} : { next: to.fullPath }
  if (session.registration === 'setup' && to.path !== '/register') return { path: '/register', query }
  if (!user && !to.meta.public) return { path: '/login', query }
  if (user && ['/login', '/register'].includes(to.path)) return user.welcomed ? '/' : localPath(to.query.next)
  if (user?.welcomed && to.path === '/welcome') return '/'
  // Not from /reset: its token must stay out of the query, which is sent to the server.
  if (user && !user.welcomed && !to.meta.public && to.path !== '/welcome') return { path: '/welcome', query }
})

const pageTitle = (path: string) => {
  if (path === '/') return t('today')
  if (path === '/archive') return t('archive')
  if (path === '/stats') return t('stats')
  if (path.startsWith('/review/')) return t('stats')
  if (path === '/feed') return t('feed')
  if (path === '/notifications') return t('news')
  if (path === '/groups' || path.startsWith('/groups/')) return t('groups')
  if (path.startsWith('/settings') || path === '/admin') return t('settings')
  if (path === '/login') return t('loginTitle')
  if (path === '/register') return t('register')
  if (path === '/reset') return t('resetTitle')
  if (path === '/welcome') return t('setupTitle')
  return ''
}

function syncTitle() {
  const title = pageTitle(router.currentRoute.value.path)
  document.title = title ? `${title} · Habit Tracker` : 'Habit Tracker'
}

router.afterEach(syncTitle)
watch(locale, () => {
  const path = router.currentRoute.value.path
  // Habit and group pages set the title from the loaded name.
  if (/^\/habits\//.test(path) || /^\/groups\/[^/]+/.test(path)) return
  syncTitle()
})
