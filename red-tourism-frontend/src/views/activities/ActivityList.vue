<template>
  <div class="page-container">
    <div class="page-header">
      <h1>近期活动</h1>
      <p>参与精彩的红色文化活动，体验历史的厚重</p>
    </div>

    <div v-loading="loading" class="activity-grid">
      <div v-for="act in activities" :key="act.id" class="activity-card" @click="$router.push(`/activities/${act.id}`)">
        <div class="act-cover">
          <img :src="act.cover || '/images/activity-default.jpg'" />
          <div class="act-status" :class="getStatusClass(act.status)">
            {{ getStatusText(act.status) }}
          </div>
        </div>
        <div class="act-body">
          <h3>{{ act.title }}</h3>
          <div class="act-info">
            <div><el-icon><Location /></el-icon> {{ act.site?.name || '遵义' }}</div>
            <div><el-icon><Calendar /></el-icon> {{ formatDate(act.start_at) }}</div>
          </div>
          <div class="act-footer">
            <span v-if="act.is_booking">
              <el-tag type="warning" size="small">可报名</el-tag>
              <span class="quota">{{ act.max_count > 0 ? `${act.reg_count}/${act.max_count}人` : '名额充足' }}</span>
            </span>
            <span class="view-detail">查看详情 →</span>
          </div>
        </div>
      </div>
    </div>

    <div v-if="!activities.length && !loading" class="empty-state">
      <el-empty description="暂无活动" />
    </div>

    <div class="pagination-wrap">
      <el-pagination v-model:current-page="page" :total="total" :page-size="9"
        layout="prev, pager, next" @current-change="load" />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import dayjs from 'dayjs'
import { activityApi } from '@/api/common'

const loading = ref(false)
const activities = ref([])
const total = ref(0)
const page = ref(1)

const load = async () => {
  loading.value = true
  try {
    const res = await activityApi.getList({ page: page.value, page_size: 9 })
    activities.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally { loading.value = false }
}

onMounted(load)
const getStatusText = (s) => ({ 1: '报名中', 2: '进行中', 3: '已结束' }[s] || '')
const getStatusClass = (s) => ({ 1: 'open', 2: 'ongoing', 3: 'closed' }[s] || '')
const formatDate = (d) => d ? dayjs(d).format('MM月DD日 HH:mm') : ''
</script>

<style lang="scss" scoped>
.page-header { text-align: center; padding: 32px 0 24px; h1 { font-size: 32px; color: var(--primary); margin-bottom: 8px; } p { color: #888; } }
.activity-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 24px; }
.activity-card {
  background: #fff; border-radius: 12px; overflow: hidden; box-shadow: var(--shadow); cursor: pointer; transition: all 0.2s;
  &:hover { transform: translateY(-4px); box-shadow: 0 8px 24px rgba(0,0,0,0.12); }
  .act-cover { position: relative; height: 180px; img { width: 100%; height: 100%; object-fit: cover; } }
  .act-status {
    position: absolute; top: 12px; right: 12px; padding: 4px 12px; border-radius: 20px; font-size: 12px; font-weight: bold; color: #fff;
    &.open { background: #27ae60; } &.ongoing { background: #e74c3c; } &.closed { background: #95a5a6; }
  }
  .act-body { padding: 16px; }
  h3 {
    font-size: 16px;
    margin-bottom: 12px;
  }
  .act-info { display: flex; flex-direction: column; gap: 6px; color: #888; font-size: 13px; margin-bottom: 12px; div { display: flex; align-items: center; gap: 6px; } }
  .act-footer { display: flex; justify-content: space-between; align-items: center; font-size: 13px; }
  .quota { color: #888; margin-left: 6px; }
  .view-detail { color: var(--primary); }
}
</style>
