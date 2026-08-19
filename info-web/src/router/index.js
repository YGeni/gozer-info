import { createRouter, createWebHistory } from 'vue-router'
import { getToken, getRole, isIdleExpired, clearLogin } from '@/utils/auth'
import HomePage from '@/components/HomePage.vue'
import LoginPage from '@/components/LoginPage.vue'
import RegisterPage from '@/components/RegisterPage.vue'
import OperationPage from '@/components/OperationPage.vue'
import ArticleDetailPage from '@/components/ArticleDetailPage.vue'

const routes = [
  {
    path: '/',
    name: 'home',
    component: HomePage
  },
  {
    path: '/login',
    name: 'login',
    component: LoginPage
  },
  {
    path: '/register',
    name: 'register',
    component: RegisterPage
  },
  {
    path: '/detail/:id',
    name: 'detail',
    component: ArticleDetailPage
  },
  {
    path: '/operation',
    name: 'operation',
    component: OperationPage
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 无需登录即可访问的公开页面
const PUBLIC_PREFIX = ['/detail/']
const PUBLIC_PATHS = ['/', '/login', '/register']

function isPublic(path) {
  return PUBLIC_PATHS.includes(path) || PUBLIC_PREFIX.some(p => path.startsWith(p))
}

// 全局路由守卫：未登录一律跳登录页；管理页仅管理员可访问
router.beforeEach((to, _from, next) => {
  // 超过空闲时限：先清除登录态，视为未登录
  if (getToken() && isIdleExpired()) {
    clearLogin()
  }

  const loggedIn = !!getToken()
  const isAdmin = getRole() === 'admin'

  if (!loggedIn) {
    // 未登录：公开页可访问，其余跳登录页
    if (isPublic(to.path)) {
      next()
    } else {
      next('/login')
    }
    return
  }

  // 已登录：不再显示登录/注册页，直接回首页
  if (to.path === '/login' || to.path === '/register') {
    next('/')
    return
  }

  // 管理后台：非管理员一律回首页
  if (to.path === '/operation' && !isAdmin) {
    next('/')
    return
  }

  next()
})

export default router
