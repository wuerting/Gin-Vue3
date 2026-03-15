<template>
  <div v-if="routeData" class="page-container">
    <div class="route-hero">
      <img :src="routeData.cover || '/images/route-default.jpg'" class="hero-img" />
      <div class="hero-info">
        <el-tag type="danger">{{ routeData.theme }}</el-tag>
        <h1>{{ routeData.name }}</h1>
        <div class="hero-stats">
          <span><el-icon><Calendar /></el-icon> {{ routeData.days }}天</span>
          <span v-if="routeData.estimate_km"><el-icon><Odometer /></el-icon> 约{{ routeData.estimate_km }}km</span>
          <span v-if="routeData.estimate_hour"><el-icon><Clock /></el-icon> 约{{ routeData.estimate_hour }}小时</span>
          <span><el-icon><Van /></el-icon> {{ routeData.transport }}</span>
        </div>
        <p>{{ routeData.description }}</p>
      </div>
    </div>

    <div class="route-layout">
      <!-- 行程时间线 -->
      <div class="timeline-section">
        <h2 class="section-title">行程安排</h2>
        <template v-for="day in dayGroups" :key="day.day">
          <div class="day-header">第{{ day.day }}天</div>
          <el-timeline>
            <el-timeline-item
              v-for="stop in day.stops"
              :key="stop.id"
              :timestamp="`停留约${stop.stay_hour}小时`"
              placement="top"
              color="#c0392b"
            >
              <div class="stop-card" @click="$router.push(`/sites/${stop.site?.id}`)">
                <img :src="stop.site?.cover || '/images/site-default.jpg'" class="stop-img" />
                <div class="stop-info">
                  <h3>{{ stop.site?.name }}</h3>
                  <p class="stop-addr">
                    <el-icon><Location /></el-icon> {{ stop.site?.address }}
                  </p>
                  <p class="stop-note" v-if="stop.note">{{ stop.note }}</p>
                </div>
              </div>
            </el-timeline-item>
          </el-timeline>
        </template>
      </div>

      <!-- 侧边收藏/保存行程 -->
      <aside class="route-sidebar">
        <el-card>
          <template #header><h3>路线信息</h3></template>
          <ul class="info-list">
            <li><el-icon><Calendar /></el-icon> 游览天数：{{ routeData.days }}天</li>
            <li><el-icon><MapLocation /></el-icon> 途经{{ routeData.sites?.length || 0 }}个点位</li>
            <li v-if="routeData.estimate_km"><el-icon><Odometer /></el-icon> 全程约{{ routeData.estimate_km }}km</li>
            <li><el-icon><Van /></el-icon> {{ routeData.transport }}</li>
          </ul>
          <div class="action-btns">
            <el-button type="primary" @click="addToItinerary">
              加入我的行程
            </el-button>
            <el-button 
              :type="isFavored ? 'danger' : 'default'" 
              @click="toggleFavorite"
            >
              <el-icon><Star /></el-icon> {{ isFavored ? '已收藏' : '收藏路线' }}
            </el-button>
          </div>
        </el-card>

        <!-- 地图 -->
        <el-card style="margin-top:16px">
          <template #header><h3>路线地图</h3></template>
          <div id="route-map" style="height:250px;border-radius:8px" />
        </el-card>
      </aside>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { routeApi, itineraryApi, favoriteApi } from '@/api/common'
import { useUserStore } from '@/stores/user'

const currentRoute = useRoute()
const router = useRouter()
const userStore = useUserStore()
const routeData = ref(null)
const isFavored = ref(false)

const loadRoute = async () => {
  const res = await routeApi.getDetail(currentRoute.params.id)
  routeData.value = res.data
  checkFavorStatus()
  initRouteMap()
}

onMounted(loadRoute)

watch(() => currentRoute.params.id, () => {
  loadRoute()
})

const dayGroups = computed(() => {
  if (!routeData.value?.sites) return []
  const groups = {}
  routeData.value.sites.forEach(s => {
    const day = s.day || 1
    if (!groups[day]) groups[day] = { day, stops: [] }
    groups[day].stops.push(s)
  })
  return Object.values(groups).sort((a, b) => a.day - b.day)
})

const initRouteMap = () => {
  if (!window.AMap || !routeData.value?.sites?.length) return
  const map = new window.AMap.Map('route-map', { zoom: 10, center: [106.9274, 27.7254] })
  routeData.value.sites.forEach(stop => {
    if (stop.site?.longitude) {
      new window.AMap.Marker({
        position: [stop.site.longitude, stop.site.latitude],
        title: stop.site.name,
      }).setMap(map)
    }
  })
}

const checkFavorStatus = async () => {
  if (!userStore.isLoggedIn) {
    isFavored.value = false
    return
  }
  try {
    const res = await favoriteApi.getList('route')
    const routeId = parseInt(currentRoute.params.id)
    isFavored.value = res.data.some(item => item.id === routeId)
  } catch (error) {
    console.error('检查收藏状态失败:', error)
  }
}

const toggleFavorite = async () => {
  if (!userStore.isLoggedIn) {
    router.push({ path: '/login', query: { redirect: currentRoute.fullPath } })
    return
  }
  try {
    const res = await favoriteApi.toggle({
      target_id: routeData.value.id,
      target_type: 'route'
    })
    isFavored.value = res.data.is_favored
    ElMessage.success(res.message)
  } catch (error) {
    ElMessage.error('操作失败，请稍后重试')
  }
}

const addToItinerary = async () => {
  if (!userStore.isLoggedIn) {
    router.push({ path: '/login', query: { redirect: currentRoute.fullPath } })
    return
  }
  const sites = routeData.value.sites?.map(s => ({
    site_id: s.site_id,
    day: s.day || 1,
    sort: s.sort,
    note: s.note,
    stay_hour: s.stay_hour,
  })) || []

  await itineraryApi.create({
    name: routeData.value.name,
    description: routeData.value.description,
    days: routeData.value.days,
    sites,
  })
  ElMessage.success('已加入我的行程')
  router.push('/user/itineraries')
}
</script>

<style lang="scss" scoped>
.route-hero {
  display: flex;
  gap: 32px;
  margin-bottom: 32px;
  background: #fff;
  border-radius: 16px;
  overflow: hidden;
  box-shadow: var(--shadow);
  .hero-img { width: 400px; object-fit: cover; flex-shrink: 0; }
  .hero-info {
    padding: 32px;
    flex: 1;
    h1 { font-size: 28px; margin: 12px 0 16px; }
    .hero-stats { display: flex; gap: 20px; color: #888; font-size: 14px; margin-bottom: 16px; span { display: flex; align-items: center; gap: 4px; } }
    p { color: #666; line-height: 1.8; }
  }
}

.route-layout {
  display: grid;
  grid-template-columns: 1fr 300px;
  gap: 24px;
}

.section-title {
  font-size: 22px;
  font-weight: bold;
  margin-bottom: 24px;
  padding-left: 12px;
  border-left: 4px solid var(--primary);
}

.day-header {
  background: var(--primary);
  color: #fff;
  padding: 8px 20px;
  border-radius: 8px;
  font-size: 16px;
  font-weight: bold;
  margin: 20px 0 16px;
  display: inline-block;
}

.stop-card {
  display: flex;
  gap: 16px;
  background: #f9f9f9;
  border-radius: 10px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.2s;
  &:hover { background: #fff5f5; box-shadow: 0 4px 12px rgba(192,57,43,0.1); }
  .stop-img { width: 120px; height: 80px; object-fit: cover; }
  .stop-info { padding: 12px; flex: 1; }
  h3 { font-size: 15px; margin-bottom: 4px; }
  .stop-addr { color: #999; font-size: 12px; display: flex; align-items: center; gap: 4px; margin-bottom: 4px; }
  .stop-note { color: #888; font-size: 13px; }
}

.info-list {
  list-style: none;
  li { display: flex; align-items: center; gap: 8px; padding: 8px 0; border-bottom: 1px solid #f5f5f5; font-size: 14px; color: #555; &:last-child { border: none; } .el-icon { color: var(--primary); } }
}

.action-btns {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 16px;
  width: 100%;
  padding: 0;
  margin: 16px 0 0 0;
  
  .el-button {
    width: 100%;
    height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
    margin: 0;
    padding: 0 12px;
    
    /* 确保图标和文本之间有适当的间距 */
    .el-icon {
      margin-right: 6px;
    }
  }
  
  /* 响应式调整 */
  @media (max-width: 768px) {
    gap: 10px;
    
    .el-button {
      height: 36px;
      font-size: 13px;
    }
  }
  
  @media (max-width: 480px) {
    gap: 8px;
    
    .el-button {
      height: 32px;
      font-size: 12px;
    }
  }
}

/* 侧边栏样式 */
.route-sidebar {
  width: 100%;
  max-width: 300px;
  padding: 0;
  margin: 0;

  /* 确保操作按钮区域在侧边栏中正确对齐 */
  .action-btns {
    width: 100%;
    box-sizing: border-box;
  }
}

/* 响应式布局调整 */
@media (max-width: 1024px) {
  .route-layout {
    grid-template-columns: 1fr;
    gap: 20px;
  }
  
  .route-sidebar {
    max-width: 100%;
  }
  
  .route-hero {
    flex-direction: column;
    gap: 20px;
    .hero-img { width: 100%; height: 250px; object-fit: cover; }
    .hero-info { padding: 24px; }
  }
}

@media (max-width: 768px) {
  .route-hero {
    .hero-info {
      padding: 20px;
      h1 { font-size: 24px; }
      .hero-stats { flex-wrap: wrap; gap: 12px; }
    }
  }
  
  .section-title {
    font-size: 20px;
    margin-bottom: 20px;
  }
  
  .day-header {
    font-size: 14px;
    padding: 6px 16px;
  }
  
  .stop-card {
    flex-direction: column;
    gap: 12px;
    .stop-img { width: 100%; height: 150px; }
    .stop-info { padding: 16px; }
  }
}
</style>
