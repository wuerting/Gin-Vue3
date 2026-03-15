<template>
  <div v-if="activity" class="page-container">
    <div class="act-detail-layout">
      <div class="act-main">
        <img :src="activity.cover || '/images/activity-default.jpg'" class="act-cover" />
        <h1>{{ activity.title }}</h1>
        <div class="act-meta-row">
          <span><el-icon><Calendar /></el-icon> {{ formatDate(activity.start_at) }} ~ {{ formatDate(activity.end_at) }}</span>
          <span><el-icon><Location /></el-icon> {{ activity.site?.name }}</span>
          <el-tag :type="getStatusType(activity.status)">{{ getStatusText(activity.status) }}</el-tag>
        </div>
        <el-card class="info-card">
          <template #header><h2>活动介绍</h2></template>
          <div class="rich-content" v-html="activity.description" />
        </el-card>
        <el-card class="info-card" v-if="activity.notice">
          <template #header><h2>注意事项</h2></template>
          <div class="rich-content" v-html="activity.notice" />
        </el-card>
      </div>

      <aside class="act-sidebar">
        <el-card class="register-card">
          <div class="reg-info">
            <div class="reg-row" v-if="activity.is_booking">
              <span>报名名额</span>
              <span>{{ activity.max_count > 0 ? `${activity.reg_count}/${activity.max_count}` : '不限' }}</span>
            </div>
            <div class="reg-row" v-if="activity.reg_deadline">
              <span>截止时间</span>
              <span>{{ formatDate(activity.reg_deadline) }}</span>
            </div>
          </div>

          <template v-if="activity.is_booking && activity.status === 1">
            <template v-if="isRegistered">
              <el-result icon="success" title="您已成功报名！" />
            </template>
            <template v-else-if="userStore.isLoggedIn">
              <el-form :model="regForm" label-width="70px" style="margin-top:16px">
                <el-form-item label="姓名"><el-input v-model="regForm.name" /></el-form-item>
                <el-form-item label="手机号"><el-input v-model="regForm.phone" /></el-form-item>
                <el-form-item label="人数">
                  <el-input-number v-model="regForm.count" :min="1" :max="10" />
                </el-form-item>
                <el-form-item label="备注"><el-input v-model="regForm.note" type="textarea" :rows="2" /></el-form-item>
              </el-form>
              <el-button type="primary" style="width:100%" @click="handleRegister" :loading="submitting">
                立即报名
              </el-button>
            </template>
            <template v-else>
              <el-button type="primary" style="width:100%" @click="$router.push('/login')">
                登录后报名
              </el-button>
            </template>
          </template>
        </el-card>
      </aside>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { activityApi } from '@/api/common'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const activity = ref(null)
const isRegistered = ref(false)
const submitting = ref(false)
const regForm = reactive({ name: '', phone: '', count: 1, note: '' })

const loadActivity = async () => {
  const res = await activityApi.getDetail(route.params.id)
  activity.value = res.data.activity
  isRegistered.value = res.data.is_registered
}

onMounted(loadActivity)

watch(() => route.params.id, () => {
  loadActivity()
})

const handleRegister = async () => {
  if (!regForm.name || !regForm.phone) {
    ElMessage.warning('请填写姓名和手机号')
    return
  }
  submitting.value = true
  try {
    await activityApi.register(activity.value.id, regForm)
    ElMessage.success('报名成功！')
    isRegistered.value = true
    activity.value.reg_count++
  } finally { submitting.value = false }
}

const formatDate = (d) => d ? dayjs(d).format('YYYY-MM-DD HH:mm') : ''
const getStatusText = (s) => ({ 1: '报名中', 2: '进行中', 3: '已结束' }[s] || '')
const getStatusType = (s) => ({ 1: 'success', 2: '', 3: 'info' }[s])
</script>

<style lang="scss" scoped>
.act-detail-layout { display: grid; grid-template-columns: 1fr 320px; gap: 24px; padding: 24px 0; }
.act-main {
  .act-cover { width: 100%; max-height: 360px; object-fit: cover; border-radius: 12px; margin-bottom: 20px; }
  h1 { font-size: 28px; margin-bottom: 12px; }
  .act-meta-row { display: flex; gap: 20px; align-items: center; color: #888; font-size: 14px; margin-bottom: 20px; span { display: flex; align-items: center; gap: 6px; } }
}
.info-card { margin-bottom: 20px; }
.register-card { position: sticky; top: 80px; }
.reg-info { padding: 12px; background: #f9f9f9; border-radius: 8px; margin-bottom: 16px; }
.reg-row { display: flex; justify-content: space-between; padding: 8px 0; border-bottom: 1px solid #eee; font-size: 14px; &:last-child { border: none; } }
</style>
