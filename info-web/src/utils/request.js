import axios from 'axios'
const service = axios.create({
  baseURL: '/api',
  timeout: 10000
})
// 统一响应拦截
service.interceptors.response.use(res => res.data)
export default service