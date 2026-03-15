<template>
  <div class="auth-page">
    <div class="auth-box">
      <div class="auth-left red-gradient">
        <h2>遵义红色旅游</h2>
        <p>传承红色基因 · 弘扬长征精神</p>
        <div class="auth-decoration">
          <el-icon size="80"><Flag /></el-icon>
        </div>
      </div>
      <div class="auth-right">
        <h1>欢迎登录</h1>
        <el-form :model="form" :rules="rules" ref="formRef" label-width="0" class="auth-form">
          <el-form-item prop="username">
            <el-input v-model="form.username" placeholder="用户名" size="large" prefix-icon="User" />
          </el-form-item>
          <el-form-item prop="password">
            <el-input v-model="form.password" type="password" placeholder="密码" size="large"
              prefix-icon="Lock" show-password @keyup.enter="handleLogin" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" size="large" style="width:100%" :loading="loading" @click="handleLogin">
              登录
            </el-button>
          </el-form-item>
        </el-form>
        <div class="auth-footer">
          还没有账号？<router-link to="/register">立即注册</router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const formRef = ref()
const loading = ref(false)

const form = reactive({ username: '', password: '' })
const rules = {
  username: [{ required: true, message: '请输入用户名' }],
  password: [{ required: true, message: '请输入密码' }],
}

const handleLogin = async () => {
  await formRef.value.validate()
  loading.value = true
  try {
    await userStore.login(form)
    ElMessage.success('登录成功')
    const redirect = route.query.redirect || '/'
    router.push(redirect)
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #f5f5f5 0%, #ffe8e8 100%);
}
.auth-box {
  display: flex;
  width: 800px;
  min-height: 500px;
  border-radius: 16px;
  overflow: hidden;
  box-shadow: 0 20px 60px rgba(0,0,0,0.15);
}
.auth-left {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px;
  text-align: center;
  h2 { font-size: 28px; font-weight: bold; margin-bottom: 12px; }
  p { font-size: 16px; opacity: 0.85; margin-bottom: 40px; }
  .auth-decoration { opacity: 0.4; }
}
.auth-right {
  width: 360px;
  background: #fff;
  padding: 48px 40px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  h1 { font-size: 24px; margin-bottom: 32px; color: #333; }
}
.auth-footer {
  text-align: center;
  color: #888;
  font-size: 14px;
  margin-top: 16px;
  a { color: var(--primary); }
}
</style>
