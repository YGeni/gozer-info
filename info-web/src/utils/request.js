import axios from 'axios'
import { getToken, clearLogin } from '@/utils/auth'

const service = axios.create({
  baseURL: '/api',
  timeout: 10000
})

// 统一请求拦截：自动携带登录 token
service.interceptors.request.use(config => {
  const token = getToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 统一响应拦截
service.interceptors.response.use(
  res => res.data,
  err => {
    // 401：未登录或 token 过期，清除登录态并回到登录页
    if (err.response && err.response.status === 401) {
      clearLogin()
      window.location.href = '/'
    }
    return Promise.reject(err)
  }
)
export default service
