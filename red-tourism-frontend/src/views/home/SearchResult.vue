<template>
  <div class="page-container">
    <h1 class="search-title">
      搜索 "<span class="keyword">{{ keyword }}</span>" 的结果
    </h1>

    <div v-loading="loading">
      <template v-if="hasResult">
        <!-- 基地结果 -->
        <div v-if="result.sites?.length" class="result-section">
          <h2>相关基地</h2>
          <div class="site-grid">
            <SiteCard v-for="site in result.sites" :key="site.id" :site="site"
              @click="$router.push(`/sites/${site.id}`)" />
          </div>
        </div>

        <!-- 路线结果 -->
        <div v-if="result.routes?.length" class="result-section">
          <h2>相关路线</h2>
          <div class="route-list">
            <div v-for="r in result.routes" :key="r.id" class="result-item" @click="$router.push(`/routes/${r.id}`)">
              <img :src="r.cover || '/images/route-default.jpg'" class="result-img" />
              <div class="result-info">
                <h3>{{ r.name }}</h3>
                <p>{{ r.days }}天 · {{ r.theme }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- 资讯结果 -->
        <div v-if="result.articles?.length" class="result-section">
          <h2>相关资讯</h2>
          <div class="article-list">
            <div v-for="a in result.articles" :key="a.id" class="result-item" @click="$router.push(`/articles/${a.id}`)">
              <img :src="a.cover || '/images/article-default.jpg'" class="result-img" />
              <div class="result-info">
                <h3>{{ a.title }}</h3>
                <p>{{ a.summary }}</p>
              </div>
            </div>
          </div>
        </div>
      </template>

      <div v-else-if="!loading" class="empty-state">
        <el-empty :description="'未找到与 ' + keyword + ' 相关的内容'" />
        <el-button type="primary" @click="$router.push('/sites')">浏览所有基地</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { commonApi } from '@/api/common'
import SiteCard from '@/components/common/SiteCard.vue'

const route = useRoute()
const loading = ref(false)
const result = ref({})
const keyword = ref(route.query.keyword || '')

const hasResult = computed(() =>
  result.value.sites?.length || result.value.routes?.length || result.value.articles?.length
)

const doSearch = async () => {
  if (!keyword.value) return
  loading.value = true
  try {
    const res = await commonApi.search(keyword.value)
    result.value = res.data || {}
  } finally { loading.value = false }
}

watch(() => route.query.keyword, (kw) => {
  keyword.value = kw || ''
  doSearch()
}, { immediate: true })
</script>

<style lang="scss" scoped>
.search-title { font-size: 24px; padding: 24px 0 20px; .keyword { color: var(--primary); } }
.result-section { margin-bottom: 32px; h2 { font-size: 18px; font-weight: bold; margin-bottom: 16px; padding-left: 10px; border-left: 4px solid var(--primary); } }
.site-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; }
.route-list, .article-list { display: flex; flex-direction: column; gap: 12px; }
.result-item {
  display: flex; gap: 16px; padding: 12px; border-radius: 8px; background: #fff; box-shadow: var(--shadow); cursor: pointer; transition: all 0.2s;
  &:hover { box-shadow: 0 8px 24px rgba(0,0,0,0.12); transform: translateY(-2px); }
  .result-img { width: 100px; height: 65px; object-fit: cover; border-radius: 6px; flex-shrink: 0; }
  .result-info { flex: 1; h3 { font-size: 15px; margin-bottom: 6px; } p { color: #888; font-size: 13px; } }
}
</style>
