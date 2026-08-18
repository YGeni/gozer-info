import { createRouter, createWebHistory } from 'vue-router'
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

export default router
