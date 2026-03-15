<template>
  <div class="dashboard">
    <h1 class="page-title">数据看板</h1>

    <!-- 统计卡片 -->
    <div class="stat-grid">
      <div class="stat-card" v-for="s in stats" :key="s.key">
        <div class="stat-icon" :style="{ background: s.color }">
          <el-icon size="28"><component :is="s.icon" /></el-icon>
        </div>
        <div class="stat-info">
          <div class="stat-value">{{ s.value }}</div>
          <div class="stat-label">{{ s.label }}</div>
        </div>
      </div>
    </div>

    <div class="dashboard-grid">
      <!-- 热门基地 -->
      <el-card class="dash-card">
        <template #header>
          <span>热门基地 TOP 5</span>
        </template>
        <div class="rank-list">
          <div v-for="(site, i) in topSites" :key="site.id" class="rank-item">
            <span :class="['rank-num', { top3: i < 3 }]">{{ i + 1 }}</span>
            <div class="rank-info">
              <span class="rank-name">{{ site.name }}</span>
              <span class="rank-sub">{{ site.district?.name }}</span>
            </div>
            <div class="rank-right">
              <el-progress
                :percentage="Math.round(site.view_count / topSites[0].view_count * 100)"
                :stroke-width="8"
                color="#c0392b"
                style="width:100px"
              />
              <span class="rank-count">{{ site.view_count }}</span>
            </div>
          </div>
        </div>
      </el-card>

      <!-- 最新评论 -->
      <el-card class="dash-card">
        <template #header><span>最新评论</span></template>
        <div class="comment-list">
          <div v-for="c in latestComments" :key="c.id" class="comment-item">
            <el-avatar :size="32">{{ c.user?.nickname?.[0] }}</el-avatar>
            <div class="comment-body">
              <div class="comment-user">{{ c.user?.nickname }}</div>
              <div class="comment-text">{{ c.content }}</div>
            </div>
            <el-rate :model-value="c.rating" disabled size="small" color="#f39c12" />
          </div>
        </div>
      </el-card>

      <!-- 快捷入口 -->
      <el-card class="dash-card">
        <template #header><span>快捷操作</span></template>
        <div class="quick-links">
          <el-button type="primary" @click="$router.push('/admin/sites/create')">
            <el-icon><Plus /></el-icon> 新增基地
          </el-button>
          <el-button @click="$router.push('/admin/articles/create')">
            <el-icon><Document /></el-icon> 发布资讯
          </el-button>
          <el-button @click="$router.push('/admin/comments')">
            <el-icon><ChatDotRound /></el-icon> 审核评论
          </el-button>
          <el-button @click="$router.push('/admin/banners')">
            <el-icon><Picture /></el-icon> 管理Banner
          </el-button>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { adminApi } from '@/api/common'

const topSites = ref([])
const latestComments = ref([])
const counts = ref({})

const stats = ref([
  { key: 'sites', label: '红色基地', icon: 'Location', color: '#e74c3c', value: 0 },
  { key: 'routes', label: '推荐路线', icon: 'MapLocation', color: '#16a085', value: 0 },
  { key: 'articles', label: '资讯文章', icon: 'Document', color: '#3498db', value: 0 },
  { key: 'activities', label: '活动', icon: 'Calendar', color: '#27ae60', value: 0 },
  { key: 'users', label: '注册用户', icon: 'User', color: '#f39c12', value: 0 },
  { key: 'comments', label: '评论数', icon: 'ChatDotRound', color: '#8e44ad', value: 0 },
  { key: 'total_views', label: '总浏览量', icon: 'View', color: '#9b59b6', value: 0 },
  { key: 'pending_comments', label: '待审评论', icon: 'Warning', color: '#e67e22', value: 0 },
])

onMounted(async () => {
  const res = await adminApi.getDashboard()
  const data = res.data
  topSites.value = data.top_sites || []
  latestComments.value = data.latest_comments || []
  counts.value = data.counts || {}
  stats.value.forEach(s => {
    s.value = counts.value[s.key] ?? 0
  })
})
</script>

<style lang="scss" scoped>
.page-title { font-size: 24px; font-weight: bold; margin-bottom: 24px; }

.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 24px;
}

.stat-card {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  display: flex;
  gap: 16px;
  align-items: center;
  box-shadow: 0 2px 8px rgba(0,0,0,0.06);
  .stat-icon { width: 56px; height: 56px; border-radius: 12px; display: flex; align-items: center; justify-content: center; color: #fff; flex-shrink: 0; }
  .stat-value { font-size: 28px; font-weight: bold; color: #333; line-height: 1; }
  .stat-label { font-size: 13px; color: #999; margin-top: 4px; }
}

.dashboard-grid {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 20px;
}

.dash-card { height: fit-content; }

.rank-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 0;
  border-bottom: 1px solid #f5f5f5;
  &:last-child { border: none; }
  .rank-num { width: 24px; height: 24px; border-radius: 6px; background: #e0e0e0; color: #666; font-size: 12px; font-weight: bold; display: flex; align-items: center; justify-content: center; flex-shrink: 0; &.top3 { background: var(--primary); color: #fff; } }
  .rank-info { flex: 1; }
  .rank-name { display: block; font-size: 14px; font-weight: 500; }
  .rank-sub { font-size: 12px; color: #999; }
  .rank-right { display: flex; align-items: center; gap: 8px; }
  .rank-count { font-size: 13px; color: #888; white-space: nowrap; }
}

.comment-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 0;
  border-bottom: 1px solid #f5f5f5;
  &:last-child { border: none; }
  .comment-body { flex: 1; }
  .comment-user { font-size: 13px; font-weight: 500; margin-bottom: 4px; }
  .comment-text { font-size: 12px; color: #888; }
}

.quick-links { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
</style>
