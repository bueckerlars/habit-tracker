import { createRouter, createWebHistory } from 'vue-router'
import AuthPage from './features/account/AuthPage.vue'
import SettingsPage from './features/account/SettingsPage.vue'
import FeedPage from './features/groups/FeedPage.vue'
import GroupPage from './features/groups/GroupPage.vue'
import GroupsPage from './features/groups/GroupsPage.vue'
import JoinPage from './features/groups/JoinPage.vue'
import ArchivePage from './features/habits/ArchivePage.vue'
import HabitPage from './features/habits/HabitPage.vue'
import TodayPage from './features/habits/TodayPage.vue'
import NotificationsPage from './features/groups/NotificationsPage.vue'
import { session } from './lib/session'

export const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: (_to, _from, saved) => saved ?? { top: 0 },
  routes: [
    { path: '/', component: TodayPage },
    { path: '/habits/:id', component: HabitPage },
    { path: '/archive', component: ArchivePage },
    { path: '/feed', component: FeedPage },
    { path: '/notifications', component: NotificationsPage },
    { path: '/groups', component: GroupsPage },
    { path: '/groups/:id', component: GroupPage },
    { path: '/groups/:group/habits/:id/:user', component: HabitPage },
    { path: '/join/:token', component: JoinPage },
    { path: '/settings/:section?', component: SettingsPage },
    { path: '/admin', redirect: '/settings/registration' },
    { path: '/login', component: AuthPage, meta: { public: true } },
    { path: '/register', component: AuthPage, meta: { public: true } },
    { path: '/reset', component: AuthPage, meta: { public: true } },
    { path: '/:rest(.*)', redirect: '/' },
  ],
})

router.beforeEach((to) => {
  if (session.registration === 'setup' && to.path !== '/register') return '/register'
  if (!session.user && !to.meta.public) return { path: '/login', query: to.path === '/' ? {} : { next: to.fullPath } }
  if (session.user && ['/login', '/register'].includes(to.path)) return '/'
})
