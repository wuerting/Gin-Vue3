<template>
  <div class="map-page">
    <!-- 地图控制栏 -->
    <div class="map-toolbar">
      <el-select v-model="selectedCategory" placeholder="选择类型" clearable @change="filterSites" style="width:160px">
        <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
      </el-select>
      <el-input v-model="searchKw" placeholder="搜索基地..." style="width:200px" @input="filterSites">
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>
      <span class="count-tip">共 {{ filteredSites.length }} 个基地</span>
      <el-button-group>
        <el-button size="small" @click="resetView">重置视图</el-button>
        <el-button size="small" @click="toggleFullscreen">全屏</el-button>
      </el-button-group>
    </div>

    <div class="map-layout">
      <!-- 地图容器 -->
      <div id="leaflet-map" class="map-container" />

      <!-- 侧边信息面板 -->
      <div class="site-panel" v-if="selectedSite">
        <div class="panel-header">
          <h3>{{ selectedSite.name }}</h3>
          <el-icon class="close-btn" @click="selectedSite = null"><Close /></el-icon>
        </div>
        <img :src="selectedSite.cover ? selectedSite.cover : '/images/site-default.jpg'"
             class="panel-cover" @error="e => e.target.src='/images/site-default.jpg'" />
        <div class="panel-body">
          <p class="panel-district">{{ selectedSite.district?.name }}</p>
          <div class="panel-rating">
            <el-rate :model-value="selectedSite.avg_rating" disabled size="small" color="#f39c12" />
            <span>{{ selectedSite.avg_rating?.toFixed(1) }}</span>
          </div>
          <p class="panel-desc">{{ selectedSite.subtitle }}</p>
          <div class="panel-btns">
            <el-button type="primary" size="small" @click="goDetail">查看详情</el-button>
            <el-button size="small" @click="navigate">导航前往</el-button>
            <el-button size="small" @click="addWaypoint(selectedSite)">添加到路线</el-button>
          </div>
        </div>
      </div>

      <!-- 路线规划面板 -->
      <div class="route-panel" v-if="waypoints.length > 0">
        <div class="panel-header">
          <h3>路线规划</h3>
          <el-icon class="close-btn" @click="clearRoute"><Close /></el-icon>
        </div>
        <div class="panel-body">
          <div class="waypoint-list">
            <div 
              v-for="(wp, index) in waypoints" 
              :key="wp.id"
              class="waypoint-item"
            >
              <span class="waypoint-index">{{ index + 1 }}</span>
              <span class="waypoint-name">{{ wp.name }}</span>
              <el-icon class="remove-btn" @click="removeWaypoint(index)"><Delete /></el-icon>
            </div>
          </div>
          <div class="route-actions">
            <el-button type="primary" size="small" @click="calculateRoute" :disabled="waypoints.length < 2">计算路线</el-button>
            <el-button size="small" @click="clearRoute">清空路线</el-button>
          </div>
        </div>
      </div>

      <!-- 基地列表 -->
      <div class="site-list-panel">
        <div
          v-for="site in filteredSites"
          :key="site.id"
          :class="['site-list-item', { active: selectedSite?.id === site.id }]"
          @click="panToSite(site)"
        >
          <div class="item-dot" />
          <div class="item-info">
            <span class="item-name">{{ site.name }}</span>
            <el-rate :model-value="site.avg_rating" disabled :max="5" size="small" color="#f39c12" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { siteApi } from '@/api/site'
import { commonApi } from '@/api/common'
import L from 'leaflet'
import 'leaflet-fullscreen'

const router = useRouter()
let map = null
let markers = []
let routeLine = null
const allSites = ref([])
const categories = ref([])
const selectedCategory = ref('')
const searchKw = ref('')
const selectedSite = ref(null)
const waypoints = ref([])

const filteredSites = computed(() => {
  let list = allSites.value
  if (selectedCategory.value) list = list.filter(s => s.category_id === selectedCategory.value)
  if (searchKw.value) list = list.filter(s => s.name.includes(searchKw.value))
  return list
})

onMounted(async () => {
  const [sites, cats] = await Promise.all([
    siteApi.getMapSites(),
    commonApi.getCategories(),
  ])
  allSites.value = sites.data || []
  categories.value = cats.data || []
  initMap()
})

onUnmounted(() => {
  if (map) { map.remove(); map = null }
})

const initMap = () => {
  if (!L) { console.warn('Leaflet 未加载'); return }
  
  // 确保容器有正确的尺寸
  const container = document.getElementById('leaflet-map')
  if (!container) {
    console.error('地图容器未找到');
    return
  }
  
  // 强制设置容器尺寸
  container.style.height = '100%'
  container.style.width = '100%'
  
  map = L.map('leaflet-map', {
    center: [27.7254, 106.9274],
    zoom: 10,
    zoomControl: true,
    attributionControl: true,
    scrollWheelZoom: true,
  })

  // 使用高德地图瓦片（更适合中国区域）
  L.tileLayer('https://webrd0{s}.is.autonavi.com/appmaptile?lang=zh_cn&size=1&scale=1&style=8&x={x}&y={y}&z={z}', {
    maxZoom: 18,
    subdomains: ['1', '2', '3', '4'],
    attribution: '© <a href="https://ditu.amap.com/">高德地图</a>'
  }).addTo(map)

  // 添加比例尺控件
  L.control.scale({
    imperial: false,
    position: 'bottomleft'
  }).addTo(map)

  // 添加全屏控件
  if (L.control.fullscreen) {
    L.control.fullscreen({
      position: 'topleft',
      title: '全屏',
      titleCancel: '退出全屏'
    }).addTo(map)
  }

  // 添加地图加载事件处理
  map.on('load', function() {
    console.log('地图加载完成');
  });

  // 添加地图瓦片加载错误处理
  map.on('tileerror', function(e) {
    console.warn('瓦片加载失败:', e);
  });

  // 添加窗口 resize 事件处理
  const handleResize = () => {
    if (map) {
      map.invalidateSize();
    }
  };
  
  window.addEventListener('resize', handleResize);
  
  // 在组件卸载时移除事件监听器
  onUnmounted(() => {
    window.removeEventListener('resize', handleResize);
    if (map) { map.remove(); map = null }
  });

  renderMarkers()
}

const redIcon = () => L.divIcon({
  html: `<div style="background:#c0392b;color:#fff;padding:3px 8px;border-radius:12px;font-size:12px;white-space:nowrap;box-shadow:0 2px 6px rgba(0,0,0,.35);font-weight:500"></div>`,
  className: '',
  iconAnchor: [0, 10],
})

const renderMarkers = () => {
  markers.forEach(m => map.removeLayer(m))
  markers = []

  filteredSites.value.forEach(site => {
    if (!site.longitude || !site.latitude) return
    const icon = L.divIcon({
      html: `<div style="background:#c0392b;color:#fff;padding:3px 8px;border-radius:12px;font-size:12px;white-space:nowrap;box-shadow:0 2px 6px rgba(0,0,0,.35);font-weight:500">${site.name}</div>`,
      className: '',
      iconAnchor: [0, 10],
    })
    const marker = L.marker([site.latitude, site.longitude], { icon, title: site.name })
    marker.on('click', () => {
      selectedSite.value = site
      map.setView([site.latitude, site.longitude], 14)
    })
    marker.addTo(map)
    markers.push(marker)
  })
}

const filterSites = () => {
  if (map) renderMarkers()
}

const panToSite = (site) => {
  selectedSite.value = site
  if (site.longitude && site.latitude && map) {
    map.setView([site.latitude, site.longitude], 15)
  }
}

const goDetail = () => {
  if (selectedSite.value) router.push(`/sites/${selectedSite.value.id}`)
}

const navigate = () => {
  const { longitude, latitude, name } = selectedSite.value
  window.open(`https://uri.amap.com/marker?position=${longitude},${latitude}&name=${encodeURIComponent(name)}`)
}

const resetView = () => {
  if (map) {
    map.setView([27.7254, 106.9274], 10)
  }
}

const toggleFullscreen = () => {
  if (map) {
    // 使用leaflet-fullscreen插件的toggleFullscreen方法
    if (map.toggleFullscreen) {
      map.toggleFullscreen()
      // 切换全屏状态时调整布局
      setTimeout(() => {
        if (map.isFullscreen()) {
          document.body.style.overflow = 'hidden'
        } else {
          document.body.style.overflow = ''
        }
      }, 100)
    } else {
      console.error('Fullscreen control not available');
    }
  }
}

const addWaypoint = (site) => {
  if (!waypoints.value.some(wp => wp.id === site.id)) {
    waypoints.value.push(site)
  }
}

const removeWaypoint = (index) => {
  waypoints.value.splice(index, 1)
  if (routeLine) {
    map.removeLayer(routeLine)
    routeLine = null
  }
}

const clearRoute = () => {
  waypoints.value = []
  if (routeLine) {
    map.removeLayer(routeLine)
    routeLine = null
  }
}

const calculateRoute = () => {
  if (waypoints.value.length < 2) return
  
  // 移除旧路线
  if (routeLine) {
    map.removeLayer(routeLine)
  }
  
  // 创建路线点
  const routePoints = waypoints.value.map(wp => [wp.latitude, wp.longitude])
  
  // 绘制路线
  routeLine = L.polyline(routePoints, {
    color: '#3498db',
    weight: 4,
    opacity: 0.8,
    dashArray: '5, 10'
  }).addTo(map)
  
  // 调整地图视图以显示整个路线
  map.fitBounds(routeLine.getBounds(), { padding: [50, 50] })
}
</script>

<style lang="scss" scoped>
.map-page {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 64px);
}

.map-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 20px;
  background: #fff;
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
  z-index: 10;
  .count-tip { color: #888; font-size: 14px; }
}

.map-layout {
  flex: 1;
  display: flex;
  position: relative;
  overflow: hidden;
}

.map-container {
  flex: 1;
  height: 100%;
  width: 100%;
  z-index: 1;
  min-height: 500px;
}

.site-panel,
.route-panel {
  position: absolute;
  top: 16px;
  right: 236px;
  width: 260px;
  background: #fff;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0,0,0,0.2);
  overflow: hidden;
  z-index: 1000;

  .panel-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 16px;
    background: var(--primary, #c0392b);
    color: #fff;
    h3 { font-size: 15px; }
    .close-btn { cursor: pointer; }
  }
  .panel-cover { width: 100%; height: 140px; object-fit: cover; }
  .panel-body { padding: 12px 16px; }
  .panel-district { color: #888; font-size: 12px; margin-bottom: 6px; }
  .panel-rating { display: flex; align-items: center; gap: 8px; margin-bottom: 8px; }
  .panel-desc { font-size: 13px; color: #555; margin-bottom: 12px; line-height: 1.5; }
  .panel-btns { display: flex; gap: 8px; flex-wrap: wrap; }
}

.route-panel {
  top: 320px;
  .waypoint-list {
    margin-bottom: 12px;
    max-height: 200px;
    overflow-y: auto;
  }
  .waypoint-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px;
    border-bottom: 1px solid #f0f0f0;
    .waypoint-index {
      width: 20px;
      height: 20px;
      border-radius: 50%;
      background: var(--primary, #c0392b);
      color: #fff;
      font-size: 12px;
      display: flex;
      align-items: center;
      justify-content: center;
      flex-shrink: 0;
    }
    .waypoint-name {
      flex: 1;
      font-size: 13px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .remove-btn {
      color: #999;
      cursor: pointer;
      &:hover { color: #ff4d4f; }
    }
  }
  .route-actions {
    display: flex;
    gap: 8px;
  }
}

.site-list-panel {
  width: 220px;
  background: #fff;
  border-left: 1px solid #eee;
  overflow-y: auto;
  z-index: 2;
}

.site-list-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px;
  border-bottom: 1px solid #f5f5f5;
  cursor: pointer;
  transition: background 0.2s;
  &:hover, &.active { background: #fff5f5; }
  &.active .item-dot { background: var(--primary, #c0392b); }

  .item-dot { width: 8px; height: 8px; border-radius: 50%; background: #ddd; flex-shrink: 0; }
  .item-info { flex: 1; min-width: 0; }
  .item-name { display: block; font-size: 13px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; margin-bottom: 4px; }
}

/* 全屏模式样式 */
.leaflet-container.leaflet-fullscreen {
  position: fixed !important;
  width: 100% !important;
  height: 100% !important;
  top: 0 !important;
  left: 0 !important;
  margin: 0 !important;
  z-index: 9999 !important;
}

/* 确保全屏时其他元素被覆盖 */
.leaflet-fullscreen-on .map-toolbar,
.leaflet-fullscreen-on .site-panel,
.leaflet-fullscreen-on .route-panel,
.leaflet-fullscreen-on .site-list-panel {
  z-index: 9998 !important;
}

/* 响应式调整 */
@media (max-width: 768px) {
  .map-page {
    height: calc(100vh - 56px);
  }
  
  .map-toolbar {
    flex-wrap: wrap;
    gap: 8px;
    padding: 8px 12px;
  }
  
  .site-list-panel {
    width: 180px;
  }
  
  .site-panel,
  .route-panel {
    width: 220px;
    right: 196px;
  }
}
</style>
