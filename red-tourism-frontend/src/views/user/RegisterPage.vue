<template>
  <div class="auth-page">
    <div class="auth-box">
      <div class="auth-left red-gradient">
        <h2>加入我们</h2>
        <p>探索遵义红色文化之旅</p>
        <div class="auth-decoration"><el-icon size="80"><Flag /></el-icon></div>
      </div>
      <div class="auth-right">
        <h1>创建账号</h1>
        <el-form :model="form" :rules="rules" ref="formRef" label-width="0" class="auth-form">
          <el-form-item prop="username">
            <el-input v-model="form.username" placeholder="用户名（3-20位）" size="large" prefix-icon="User" />
          </el-form-item>
          <el-form-item prop="email">
            <el-input v-model="form.email" placeholder="邮箱" size="large" prefix-icon="Message" />
          </el-form-item>
          <el-form-item prop="nickname">
            <el-input v-model="form.nickname" placeholder="昵称（可选）" size="large" prefix-icon="Edit" />
          </el-form-item>
          <el-form-item prop="password">
            <el-input v-model="form.password" type="password" placeholder="密码（6位以上）" size="large"
              prefix-icon="Lock" show-password />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" size="large" style="width:100%" :loading="loading" @click="handleRegister">
              注册
            </el-button>
          </el-form-item>
        </el-form>
        <div class="auth-footer">
          已有账号？<router-link to="/login">立即登录</router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()
const formRef = ref()
const loading = ref(false)

const form = reactive({ username: '', email: '', nickname: '', password: '' })
const rules = {
  username: [{ required: true, min: 3, max: 20, message: '用户名3-20位' }],
  email: [{ required: true, type: 'email', message: '请输入有效邮箱' }],
  password: [{ required: true, min: 6, message: '密码至少6位' }],
}

const handleRegister = async () => {
  await formRef.value.validate()
  loading.value = true
  try {
    await userStore.register(form)
    ElMessage.success('注册成功！')
    router.push('/')
  } finally { loading.value = false }
}
</script>

<style lang="scss" scoped>
.auth-page { min-height: 100vh; display: flex; align-items: center; justify-content: center; background: linear-gradient(135deg, #f5f5f5 0%, #ffe8e8 100%); }
.auth-box { display: flex; width: 800px; min-height: 500px; border-radius: 16px; overflow: hidden; box-shadow: 0 20px 60px rgba(0,0,0,0.15); }
.auth-left { flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; padding: 40px; text-align: center; h2 { font-size: 28px; font-weight: bold; margin-bottom: 12px; } p { font-size: 16px; opacity: 0.85; margin-bottom: 40px; } .auth-decoration { opacity: 0.4; } }
.auth-right { width: 380px; background: #fff; padding: 48px 40px; display: flex; flex-direction: column; justify-content: center; h1 { font-size: 24px; margin-bottom: 32px; color: #333; } }
.auth-footer { text-align: center; color: #888; font-size: 14px; margin-top: 16px; a { color: var(--primary); } }
</style>
