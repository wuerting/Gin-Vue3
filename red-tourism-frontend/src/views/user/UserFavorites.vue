<template>
  <div>
    <h2 class="section-title">我的收藏</h2>
    <el-tabs v-model="activeTab" @tab-change="load">
      <el-tab-pane label="收藏的基地" name="site" />
      <el-tab-pane label="收藏的路线" name="route" />
      <el-tab-pane label="收藏的资讯" name="article" />
    </el-tabs>

    <div v-loading="loading">
      <!-- 基地列表 -->
      <div v-if="activeTab === 'site'" class="site-grid">
        <SiteCard v-for="site in list" :key="site.id" :site="site"
          @click="$router.push(`/sites/${site.id}`)" />
      </div>
      <!-- 路线/资讯列表 -->
      <div v-else class="simple-list">
        <div v-for="item in list" :key="item.id" class="simple-item"
          @click="$router.push(`/${activeTab}s/${item.id}`)">
          <img :src="item.cover || '/images/default.jpg'" class="item-img" />
          <div class="item-info">
            <h3>{{ item.name || item.title }}</h3>
            <p>{{ item.description || item.summary }}</p>
          </div>
          <el-icon><ArrowRight /></el-icon>
        </div>
      </div>

      <div v-if="!list.length && !loading" class="empty-state">
        <el-empty description="暂无收藏" />
        <el-button type="primary" @click="$router.push(`/${activeTab}s`)">去探索</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { favoriteApi } from '@/api/common'
import SiteCard from '@/components/common/SiteCard.vue'

const activeTab = ref('site')
const loading = ref(false)
const list = ref([])

const load = async () => {
  loading.value = true
  try {
    const res = await favoriteApi.getList(activeTab.value)
    list.value = res.data || []
  } finally { loading.value = false }
}

onMounted(load)
</script>

<style lang="scss" scoped>
.section-title { font-size: 18px; font-weight: bold; margin-bottom: 20px; }
.site-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; margin-top: 16px; }
.simple-list { display: flex; flex-direction: column; gap: 12px; margin-top: 16px; }
.simple-item {
  display: flex; align-items: center; gap: 16px; padding: 12px; border-radius: 8px; border: 1px solid #f0f0f0; cursor: pointer; transition: all 0.2s;
  &:hover { background: #fafafa; box-shadow: var(--shadow); }
  .item-img { width: 80px; height: 55px; object-fit: cover; border-radius: 6px; flex-shrink: 0; }
  .item-info { flex: 1; h3 { font-size: 15px; margin-bottom: 4px; } p { color: #888; font-size: 13px; } }
}
</style>
