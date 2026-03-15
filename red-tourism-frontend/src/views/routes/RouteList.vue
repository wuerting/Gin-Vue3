<template>
  <div class="page-container">
    <div class="page-header">
      <h1>精品线路推荐</h1>
      <p>专业策划的红色旅游路线，带您深度体验遵义红色文化</p>
    </div>

    <!-- 主题筛选 -->
    <div class="theme-filter">
      <div
        v-for="theme in themes"
        :key="theme.value"
        :class="['theme-btn', { active: selectedTheme === theme.value }]"
        @click="selectedTheme = theme.value; loadRoutes()"
      >
        {{ theme.label }}
      </div>
    </div>

    <div v-loading="loading">
      <div class="route-list">
        <div
          v-for="route in routes"
          :key="route.id"
          class="route-card"
        >
          <div class="route-cover">
            <img :src="route.cover || '/images/route-default.jpg'" :alt="route.name" />
            <span class="days-badge">{{ route.days }}天{{ route.days === 1 ? '1' : route.days }}夜</span>
          </div>
          <div class="route-body" @click="$router.push(`/routes/${route.id}`)">
            <div class="route-theme-tag">
              <el-tag type="danger" size="small">{{ route.theme }}</el-tag>
            </div>
            <h2>{{ route.name }}</h2>
            <p class="route-desc">{{ route.description }}</p>
            <div class="route-stats">
              <span><el-icon><Van /></el-icon> {{ route.transport || '自驾/公共交通' }}</span>
              <span v-if="route.estimate_km"><el-icon><Odometer /></el-icon> 约{{ route.estimate_km }}km</span>
              <span v-if="route.estimate_hour"><el-icon><Clock /></el-icon> 约{{ route.estimate_hour }}小时</span>
              <span><el-icon><View /></el-icon> {{ route.view_count }}</span>
            </div>
          </div>
          <div class="route-actions">
            <el-button 
              :type="isRouteFavored(route.id) ? 'danger' : 'default'" 
              size="small" 
              circle 
              @click.stop="toggleRouteFavorite(route)"
              title="收藏"
            >
              <el-icon><Star /></el-icon>
            </el-button>
            <div class="route-arrow">
              <el-icon><ArrowRight /></el-icon>
            </div>
          </div>
        </div>
      </div>

      <div v-if="!routes.length && !loading" class="empty-state">
        <el-empty description="暂无线路数据" />
      </div>
    </div>

    <div class="pagination-wrap">
      <el-pagination
        v-model:current-page="page"
        :total="total"
        :page-size="10"
        layout="prev, pager, next"
        @current-change="loadRoutes"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { routeApi, favoriteApi } from '@/api/common'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()
const loading = ref(false)
const routes = ref([])
const total = ref(0)
const page = ref(1)
const selectedTheme = ref('')
const favoredRouteIds = ref(new Set())

const themes = [
  { label: '全部', value: '' },
  { label: '经典线路', value: '经典' },
  { label: '研学线路', value: '研学' },
  { label: '亲子线路', value: '亲子' },
  { label: '红色文化', value: '红色' },
]

const loadRoutes = async () => {
  loading.value = true
  try {
    const res = await routeApi.getList({ page: page.value, theme: selectedTheme.value })
    routes.value = res.data?.list || []
    total.value = res.data?.total || 0
    await loadFavoredRoutes()
  } finally {
    loading.value = false
  }
}

const loadFavoredRoutes = async () => {
  if (!userStore.isLoggedIn) {
    favoredRouteIds.value = new Set()
    return
  }
  try {
    const res = await favoriteApi.getList('route')
    favoredRouteIds.value = new Set(res.data.map(item => item.id))
  } catch (error) {
    console.error('加载收藏状态失败:', error)
  }
}

const isRouteFavored = (routeId) => {
  return favoredRouteIds.value.has(routeId)
}

const toggleRouteFavorite = async (route) => {
  if (!userStore.isLoggedIn) {
    router.push({ path: '/login', query: { redirect: router.currentRoute.value.fullPath } })
    return
  }
  try {
    const res = await favoriteApi.toggle({
      target_id: route.id,
      target_type: 'route'
    })
    if (res.data.is_favored) {
      favoredRouteIds.value.add(route.id)
    } else {
      favoredRouteIds.value.delete(route.id)
    }
    ElMessage.success(res.message)
  } catch (error) {
    ElMessage.error('操作失败，请稍后重试')
  }
}

onMounted(loadRoutes)
</script>

<style lang="scss" scoped>
.page-header {
  text-align: center;
  padding: 40px 0 20px;
  h1 { font-size: 32px; color: var(--primary); margin-bottom: 8px; }
  p { color: #888; }
}

.theme-filter {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
  .theme-btn {
    padding: 8px 20px;
    border-radius: 24px;
    border: 2px solid #e0e0e0;
    cursor: pointer;
    font-size: 14px;
    transition: all 0.2s;
    &:hover, &.active {
      border-color: var(--primary);
      background: var(--primary);
      color: #fff;
    }
  }
}

.route-list { display: flex; flex-direction: column; gap: 20px; }

.route-card {
  display: flex;
  gap: 20px;
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: var(--shadow);
  transition: all 0.2s;
  &:hover { box-shadow: 0 8px 24px rgba(0,0,0,0.15); transform: translateY(-2px); }

  .route-cover {
    position: relative;
    width: 280px;
    flex-shrink: 0;
    img { width: 100%; height: 100%; object-fit: cover; min-height: 180px; }
    .days-badge {
      position: absolute;
      bottom: 12px;
      left: 12px;
      background: rgba(192,57,43,0.9);
      color: #fff;
      padding: 4px 12px;
      border-radius: 20px;
      font-size: 13px;
    }
  }

  .route-body {
    flex: 1;
    padding: 20px 0;
    cursor: pointer;
    .route-theme-tag { margin-bottom: 8px; }
    h2 { font-size: 20px; margin-bottom: 10px; }
    .route-desc { color: #888; font-size: 14px; line-height: 1.7; margin-bottom: 16px; }
    .route-stats { display: flex; gap: 20px; color: #999; font-size: 13px; span { display: flex; align-items: center; gap: 4px; } }
  }

  .route-actions {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 16px;
    padding: 20px 16px;
    .route-arrow {
      color: #ccc;
      font-size: 20px;
    }
  }
}
</style>
