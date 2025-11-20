import { createRouter, createWebHistory } from 'vue-router'
import NotesView from './pages/NotesView.vue'
import RemindersView from './pages/RemindersView.vue'
import ImageRecognizeView from './pages/ImageRecognizeView.vue'
import ChatView from './pages/ChatView.vue'
import GraphView from "./pages/GraphView.vue";
import TimelineView from "./pages/TimelineView.vue";
import PeopleView from "./pages/PeopleView.vue";
import PersonDetail from "./pages/PersonDetail.vue";
import PromisesOverview from "./pages/PromisesOverview.vue";
import SettingsView from "./pages/SettingsView.vue";
import ReviewView from "./pages/ReviewView.vue";
import LoginView from "./pages/LoginView.vue";
import SearchView from "./pages/SearchView.vue";

const routes = [
    { path: '/login', component: LoginView, meta: { requiresAuth: false } },
    { path: '/', redirect: '/dashboard' },
    { path: '/dashboard', component: () => import('./pages/DashboardView.vue'), meta: { requiresAuth: true, title: '仪表盘' } },
    { path: '/chat', component: ChatView, meta: { requiresAuth: true } },
    { path: '/notes', component: NotesView, meta: { requiresAuth: true } },
    { path: '/reminders', component: RemindersView, meta: { requiresAuth: true } },
    { path: '/images', component: ImageRecognizeView, meta: { requiresAuth: true } },
    { path: '/graph', component: GraphView, meta: { requiresAuth: true } },
    { path: '/timeline', component: TimelineView, meta: { requiresAuth: true } },
    { path: '/people', component: PeopleView, meta: { requiresAuth: true } },
    { path: '/people/:id', component: PersonDetail, meta: { requiresAuth: true } },
    { path: '/promises', component: PromisesOverview, meta: { requiresAuth: true } },
    { path: '/settings', component: SettingsView, meta: { requiresAuth: true } },
    { path: '/review', component: ReviewView, meta: { requiresAuth: true } },
    {
        path: '/knowledge',
        name: 'KnowledgeCenter',
        component: () => import('./pages/KnowledgeCenter.vue'),
        meta: { title: '知识中心', requiresAuth: true }
    },
    { path: '/search', component: SearchView, meta: { requiresAuth: true } },
    { path: '/habits', component: () => import('./pages/HabitsView.vue'), meta: { requiresAuth: true, title: '使用习惯' } },
    { path: '/analytics', component: () => import('./pages/AnalyticsView.vue'), meta: { requiresAuth: true, title: '数据分析' } },
    { path: '/voice-note', component: () => import('./pages/VoiceNoteView.vue'), meta: { requiresAuth: true, title: '语音笔记' } },
    { path: '/map', component: () => import('./pages/MapView.vue'), meta: { requiresAuth: true, title: '地图服务' } },
]

const router = createRouter({ history: createWebHistory(), routes })

// 路由守卫
let isNavigating = false // 防止循环导航

router.beforeEach((to, from, next) => {
  // 如果正在导航中，直接放行，避免循环
  if (isNavigating) {
    next()
    return
  }

  const token = localStorage.getItem('auth_token')
  const requiresAuth = to.meta.requiresAuth !== false

  if (requiresAuth && !token) {
    // 需要认证但未登录，跳转到登录页
    // 避免循环重定向
    if (to.path !== '/login') {
      isNavigating = true
      next('/login')
      setTimeout(() => { isNavigating = false }, 100)
    } else {
      next()
    }
  } else if (to.path === '/login' && token) {
    // 已登录访问登录页，跳转到首页
    // 避免循环重定向
    if (from.path && from.path !== '/dashboard' && from.path !== '/') {
      isNavigating = true
      next('/dashboard')
      setTimeout(() => { isNavigating = false }, 100)
    } else {
      next()
    }
  } else {
    next()
  }
})

export default router
