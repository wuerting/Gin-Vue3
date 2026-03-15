import axios from 'axios'
import { ElMessage } from 'element-plus'
import NProgress from 'nprogress'

const request = axios.create({
  baseURL: '/api/v1',
  timeout: 15000,
})

// 请求拦截器
request.interceptors.request.use(
  (config) => {
    NProgress.start()
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    NProgress.done()
    return Promise.reject(error)
  }
)

// 响应拦截器
request.interceptors.response.use(
  (response) => {
    NProgress.done()
    const { code, message, data } = response.data
    if (code === 200) {
      return response.data
    }
    if (code === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      // 仅在需要登录的页面才跳转，避免公开页面被强制重定向
      const protectedPaths = ['/user', '/admin']
      const currentPath = window.location.pathname
      if (protectedPaths.some(p => currentPath.startsWith(p))) {
        window.location.href = '/login?redirect=' + encodeURIComponent(currentPath)
      }
      return Promise.reject(new Error('请先登录'))
    }
    ElMessage.error(message || '请求失败')
    return Promise.reject(new Error(message))
  },
  (error) => {
    NProgress.done()
    const msg = error.response?.data?.message || '网络错误，请稍后重试'
    ElMessage.error(msg)
    return Promise.reject(error)
  }
)

export default request
