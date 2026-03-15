<template>
  <div class="page-container">
    <div class="page-header">
      <h1>红色基地探索</h1>
      <p>遵义市 {{ total }} 处红色旅游基地，带您感受历史的温度</p>
    </div>

    <div class="filter-bar">
      <!-- 关键词搜索 -->
      <el-input
        v-model="filters.keyword"
        placeholder="搜索基地名称..."
        clearable
        style="width: 220px"
        @change="loadSites"
      >
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>

      <!-- 区县筛选 -->
      <el-select v-model="filters.district_id" placeholder="选择区县" clearable @change="loadSites" style="width:140px">
        <el-option v-for="d in districts" :key="d.id" :label="d.name" :value="d.id" />
      </el-select>

      <!-- 分类筛选 -->
      <el-select v-model="filters.category_id" placeholder="选择类型" clearable @change="loadSites" style="width:160px">
        <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
      </el-select>

      <!-- 预约筛选 -->
      <el-checkbox v-model="filters.is_booking" @change="loadSites">仅看预约基地</el-checkbox>

      <!-- 排序 -->
      <el-select v-model="filters.sort" @change="loadSites" style="width:120px">
        <el-option label="按热度" value="view_count" />
        <el-option label="按评分" value="avg_rating" />
        <el-option label="最新添加" value="created_at" />
      </el-select>
    </div>

    <div v-loading="loading">
      <div v-if="sites.length" class="site-grid">
        <SiteCard
          v-for="site in sites"
          :key="site.id"
          :site="site"
          @click="$router.push(`/sites/${site.id}`)"
        />
      </div>
      <div v-else class="empty-state">
        <el-empty description="暂无符合条件的基地" />
      </div>
    </div>

    <div class="pagination-wrap">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[12, 24, 36]"
        layout="total, sizes, prev, pager, next"
        @current-change="loadSites"
        @size-change="loadSites"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { siteApi } from '@/api/site'
import { commonApi } from '@/api/common'
import SiteCard from '@/components/common/SiteCard.vue'

const route = useRoute()
const loading = ref(false)
const sites = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(12)
const districts = ref([])
const categories = ref([])

const filters = reactive({
  keyword: '',
  district_id: route.query.district_id || '',
  category_id: route.query.category_id || '',
  is_booking: false,
  sort: 'view_count',
})

const loadSites = async () => {
  loading.value = true
  try {
    const res = await siteApi.getList({
      page: page.value,
      page_size: pageSize.value,
      ...filters,
      is_booking: filters.is_booking ? '1' : '',
    })
    sites.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  const [d, c] = await Promise.all([commonApi.getDistricts(), commonApi.getCategories()])
  districts.value = d.data || []
  categories.value = c.data || []
  loadSites()
})
</script>

<style lang="scss" scoped>
.page-header {
  text-align: center;
  padding: 40px 0 20px;
  h1 { font-size: 32px; color: var(--primary); margin-bottom: 8px; }
  p { color: #888; font-size: 15px; }
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  align-items: center;
  padding: 20px;
  background: #fff;
  border-radius: 12px;
  margin-bottom: 24px;
  box-shadow: var(--shadow);
}

.site-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}
</style>
