import { defineStore } from 'pinia'
import { authApi } from '@/api/auth'

export const useUserStore = defineStore('user', {
  state: () => ({
    token: localStorage.getItem('token') || '',
    userInfo: JSON.parse(localStorage.getItem('user') || 'null'),
  }),

  getters: {
    isLoggedIn: (state) => !!state.token,
    isAdmin: (state) => state.userInfo?.role === 'admin',
    isOperator: (state) => ['admin', 'operator'].includes(state.userInfo?.role),
    nickname: (state) => state.userInfo?.nickname || state.userInfo?.username || '用户',
    avatar: (state) => state.userInfo?.avatar || '',
  },

  actions: {
    async login(data) {
      const res = await authApi.login(data)
      this.token = res.data.token
      this.userInfo = res.data.user
      localStorage.setItem('token', this.token)
      localStorage.setItem('user', JSON.stringify(this.userInfo))
      return res
    },

    async register(data) {
      const res = await authApi.register(data)
      this.token = res.data.token
      this.userInfo = res.data.user
      localStorage.setItem('token', this.token)
      localStorage.setItem('user', JSON.stringify(this.userInfo))
      return res
    },

    async fetchProfile() {
      const res = await authApi.getProfile()
      this.userInfo = res.data
      localStorage.setItem('user', JSON.stringify(this.userInfo))
    },

    logout() {
      this.token = ''
      this.userInfo = null
      localStorage.removeItem('token')
      localStorage.removeItem('user')
    },
  },
})
