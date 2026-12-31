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

declare module 'vue-router' {
  interface RouteMeta {
    title?:
      | 'today'
      | 'archive'
      | 'stats'
      | 'review'
      | 'feed'
      | 'news'
      | 'groups'
      | 'settings'
      | 'setupTitle'
      | 'loginTitle'
      | 'register'
      | 'resetTitle'
  }
}

export const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: (_to, _from, saved) => saved ?? { top: 0 },
  routes: [
    { path: '/', component: TodayPage, meta: { title: 'today' } },
    { path: '/habits/:id', component: HabitPage },
    { path: '/archive', component: ArchivePage, meta: { title: 'archive' } },
    { path: '/stats', component: StatsPage, meta: { title: 'stats' } },
    { path: '/review/:year(\\d{4})', component: ReviewPage, meta: { title: 'review' } },
    { path: '/feed', component: FeedPage, meta: { title: 'feed' } },
    { path: '/notifications', component: NotificationsPage, meta: { title: 'news' } },
    { path: '/groups', component: GroupsPage, meta: { title: 'groups' } },
    { path: '/groups/:id', component: GroupPage },
    { path: '/groups/:group/habits/:id/:user', component: HabitPage },
    { path: '/join/:token', component: JoinPage },
    { path: '/settings/:section?', component: SettingsPage, meta: { title: 'settings' } },
    { path: '/admin', redirect: '/settings/registration' },
    {
      path: '/welcome',
      component: () => import('./features/welcome/WelcomePage.vue'),
      meta: { title: 'setupTitle', fullscreen: true },
    },
    { path: '/login', component: AuthPage, meta: { title: 'loginTitle', public: true } },
    { path: '/register', component: AuthPage, meta: { title: 'register', public: true } },
    { path: '/reset', component: AuthPage, meta: { title: 'resetTitle', public: true } },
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

function setTitle() {
  const { title } = router.currentRoute.value.meta
  document.title = title ? `${t(title)} · Habit Tracker` : 'Habit Tracker'
}
router.afterEach((to, from) => {
  // Pages without a title set the name of what they loaded, which must survive a change of only the query.
  if (to.meta.title || to.path !== from.path) setTitle()
})
watch(locale, () => {
  if (router.currentRoute.value.meta.title) setTitle()
})
