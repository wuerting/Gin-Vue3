<template>
  <div>
    <h2 class="section-title">我的报名</h2>
    <div v-loading="loading">
      <div v-for="reg in registrations" :key="reg.id" class="reg-card"
        @click="$router.push(`/activities/${reg.activity_id}`)">
        <div class="reg-activity">
          <img :src="reg.activity?.cover || '/images/activity-default.jpg'" class="reg-img" />
          <div class="reg-info">
            <h3>{{ reg.activity?.title }}</h3>
            <p><el-icon><Location /></el-icon> {{ reg.activity?.site?.name }}</p>
            <p><el-icon><Calendar /></el-icon> {{ formatDate(reg.activity?.start_at) }}</p>
          </div>
        </div>
        <div class="reg-detail">
          <div>{{ reg.name }} · {{ reg.count }}人</div>
          <el-tag :type="getStatusType(reg.status)" size="small">
            {{ { 1: '已报名', 2: '已签到', 0: '已取消' }[reg.status] }}
          </el-tag>
        </div>
      </div>

      <div v-if="!registrations.length && !loading" class="empty-state">
        <el-empty description="还没有报名记录" />
        <el-button type="primary" @click="$router.push('/activities')">浏览活动</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import dayjs from 'dayjs'
import { activityApi } from '@/api/common'

const loading = ref(false)
const registrations = ref([])

const load = async () => {
  loading.value = true
  try {
    const res = await activityApi.getMyRegistrations()
    registrations.value = res.data || []
  } finally { loading.value = false }
}

const formatDate = (d) => d ? dayjs(d).format('MM月DD日 HH:mm') : '--'
const getStatusType = (s) => ({ 1: 'success', 2: '', 0: 'info' }[s])
onMounted(load)
</script>

<style lang="scss" scoped>
.section-title { font-size: 18px; font-weight: bold; margin-bottom: 20px; }
.reg-card {
  display: flex; justify-content: space-between; align-items: center;
  padding: 16px; border: 1px solid #f0f0f0; border-radius: 10px; margin-bottom: 12px; cursor: pointer; transition: all 0.2s;
  &:hover { border-color: var(--primary); box-shadow: 0 4px 12px rgba(192,57,43,0.1); }
}
.reg-activity { display: flex; gap: 14px; align-items: center; flex: 1; }
.reg-img { width: 100px; height: 65px; object-fit: cover; border-radius: 6px; }
.reg-info { flex: 1; h3 { font-size: 15px; margin-bottom: 6px; } p { color: #888; font-size: 12px; display: flex; align-items: center; gap: 4px; margin-bottom: 4px; } }
.reg-detail { text-align: right; display: flex; flex-direction: column; gap: 8px; align-items: flex-end; font-size: 13px; color: #555; }
</style>
