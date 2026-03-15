<template>
  <div>
    <h2 class="section-title">个人资料</h2>
    <el-form :model="form" label-width="80px" style="max-width:500px">
      <el-form-item label="头像">
        <el-upload :action="uploadUrl" :headers="uploadHeaders" :show-file-list="false"
          accept="image/*" :on-success="handleAvatarSuccess">
          <el-avatar :src="form.avatar" :size="72" style="cursor:pointer">
            {{ userStore.nickname?.[0] }}
          </el-avatar>
        </el-upload>
        <span style="margin-left:12px;color:#999;font-size:12px">点击头像上传</span>
      </el-form-item>
      <el-form-item label="用户名">
        <el-input :value="userStore.userInfo?.username" disabled />
      </el-form-item>
      <el-form-item label="昵称">
        <el-input v-model="form.nickname" />
      </el-form-item>
      <el-form-item label="手机号">
        <el-input v-model="form.phone" />
      </el-form-item>
      <el-form-item label="邮箱">
        <el-input :value="userStore.userInfo?.email" disabled />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="saveProfile" :loading="saving">保存资料</el-button>
      </el-form-item>
    </el-form>

    <el-divider />

    <h2 class="section-title">修改密码</h2>
    <el-form :model="pwdForm" label-width="100px" style="max-width:500px">
      <el-form-item label="原密码">
        <el-input v-model="pwdForm.old_password" type="password" show-password />
      </el-form-item>
      <el-form-item label="新密码">
        <el-input v-model="pwdForm.new_password" type="password" show-password />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="changePassword">修改密码</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { authApi } from '@/api/auth'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const saving = ref(false)
const uploadUrl = '/api/v1/upload'
const uploadHeaders = { Authorization: `Bearer ${localStorage.getItem('token')}` }

const form = reactive({
  nickname: userStore.userInfo?.nickname || '',
  phone: userStore.userInfo?.phone || '',
  avatar: userStore.userInfo?.avatar || '',
})

const pwdForm = reactive({ old_password: '', new_password: '' })

const handleAvatarSuccess = (res) => {
  form.avatar = res.data?.url || ''
}

const saveProfile = async () => {
  saving.value = true
  try {
    await authApi.updateProfile(form)
    await userStore.fetchProfile()
    ElMessage.success('资料已更新')
  } finally { saving.value = false }
}

const changePassword = async () => {
  if (!pwdForm.old_password || !pwdForm.new_password) {
    ElMessage.warning('请填写完整')
    return
  }
  await authApi.changePassword(pwdForm)
  ElMessage.success('密码修改成功，请重新登录')
  userStore.logout()
}
</script>

<style lang="scss" scoped>
.section-title { font-size: 18px; font-weight: bold; margin-bottom: 20px; }
</style>
