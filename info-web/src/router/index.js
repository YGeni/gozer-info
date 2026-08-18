import { createRouter, createWebHistory } from 'vue-router'
import { getToken, isIdleExpired, clearLogin } from '@/utils/auth'
import LoginPage from '@/components/LoginPage.vue'
import RegisterPage from '@/components/RegisterPage.vue'
import OperationPage from '@/components/OperationPage.vue'

const routes = [
  {
    path: '/',
    name: 'login',
    component: LoginPage
  },
  {
    path: '/register',
    name: 'register',
    component: RegisterPage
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

// 无需登录即可访问的白名单页面
const WHITE_LIST = ['/', '/register']

// 全局路由守卫：未登录一律跳回登录页
router.beforeEach((to, _from, next) => {
  // 超过空闲时限：先清除登录态，视为未登录
  if (getToken() && isIdleExpired()) {
    clearLogin()
  }

  const loggedIn = !!getToken()

  if (!loggedIn) {
    // 未登录：只允许访问白名单（登录页/注册页），其余一律跳回登录页
    if (WHITE_LIST.includes(to.path)) {
      next()
    } else {
      next('/')
    }
  } else {
    // 已登录：访问登录页/注册页时直接进入操作页
    if (WHITE_LIST.includes(to.path)) {
      next('/operation')
    } else {
      next()
    }
  }
})

export default router
