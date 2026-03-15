<template>
  <div class="page-container">
    <div class="page-header">
      <h1>红色资讯</h1>
    </div>

    <div class="main-layout">
      <div class="article-main">
        <!-- 分类Tab -->
        <el-tabs v-model="category" @tab-change="loadArticles">
          <el-tab-pane label="全部" name="" />
          <el-tab-pane label="公告通知" name="notice" />
          <el-tab-pane label="最新新闻" name="news" />
          <el-tab-pane label="旅游攻略" name="guide" />
          <el-tab-pane label="基地动态" name="dynamic" />
        </el-tabs>

        <div v-loading="loading">
          <div class="article-card" v-for="a in articles" :key="a.id">
            <img :src="a.cover || '/images/article-default.jpg'" class="art-cover" />
            <div class="art-body" @click="$router.push(`/articles/${a.id}`)">
              <div class="art-tags">
                <el-tag :type="getCatType(a.category)" size="small">{{ getCatLabel(a.category) }}</el-tag>
                <el-tag v-if="a.is_top" type="danger" size="small">置顶</el-tag>
              </div>
              <h2 class="art-title">{{ a.title }}</h2>
              <p class="art-summary">{{ a.summary }}</p>
              <div class="art-meta">
                <span>{{ formatDate(a.publish_at) }}</span>
                <span><el-icon><View /></el-icon> {{ a.view_count }}</span>
              </div>
            </div>
            <div class="art-actions">
              <el-button 
                :type="isArticleFavored(a.id) ? 'danger' : 'default'" 
                size="small" 
                circle 
                @click.stop="toggleArticleFavorite(a)"
                title="收藏"
              >
                <el-icon><Star /></el-icon>
              </el-button>
            </div>
          </div>
        </div>

        <div class="pagination-wrap">
          <el-pagination v-model:current-page="page" :total="total" :page-size="10"
            layout="prev, pager, next" @current-change="loadArticles" />
        </div>
      </div>

      <!-- 右侧 -->
      <aside class="article-sidebar">
        <el-card>
          <template #header><h3>热门资讯</h3></template>
          <div v-for="(a, i) in hotArticles" :key="a.id" class="hot-item" @click="$router.push(`/articles/${a.id}`)">
            <span :class="['hot-rank', { top3: i < 3 }]">{{ i + 1 }}</span>
            <div class="hot-content">
              <span class="hot-title">{{ a.title }}</span>
              <span class="hot-meta">{{ formatDate(a.publish_at) }} <el-icon><View /></el-icon> {{ a.view_count }}</span>
            </div>
          </div>
        </el-card>
      </aside>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { View } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import { articleApi, favoriteApi } from '@/api/common'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()
const loading = ref(false)
const articles = ref([])
const hotArticles = ref([])
const total = ref(0)
const page = ref(1)
const category = ref('')
const favoredArticleIds = ref(new Set())

const loadArticles = async () => {
  loading.value = true
  try {
    const res = await articleApi.getList({ page: page.value, category: category.value })
    articles.value = res.data?.list || []
    total.value = res.data?.total || 0
    await loadFavoredArticles()
  } finally { loading.value = false }
}

const loadFavoredArticles = async () => {
  if (!userStore.isLoggedIn) {
    favoredArticleIds.value = new Set()
    return
  }
  try {
    const res = await favoriteApi.getList('article')
    favoredArticleIds.value = new Set(res.data.map(item => item.id))
  } catch (error) {
    console.error('加载收藏状态失败:', error)
  }
}

const isArticleFavored = (articleId) => {
  return favoredArticleIds.value.has(articleId)
}

const toggleArticleFavorite = async (article) => {
  if (!userStore.isLoggedIn) {
    router.push({ path: '/login', query: { redirect: router.currentRoute.value.fullPath } })
    return
  }
  try {
    const res = await favoriteApi.toggle({
      target_id: article.id,
      target_type: 'article'
    })
    if (res.data.is_favored) {
      favoredArticleIds.value.add(article.id)
    } else {
      favoredArticleIds.value.delete(article.id)
    }
    ElMessage.success(res.message)
  } catch (error) {
    ElMessage.error('操作失败，请稍后重试')
  }
}

onMounted(async () => {
  loadArticles()
  const res = await articleApi.getList({ page: 1, page_size: 8 })
  hotArticles.value = (res.data?.list || []).sort((a, b) => b.view_count - a.view_count).slice(0, 8)
})

const getCatLabel = (c) => ({ news: '新闻', guide: '攻略', notice: '公告', dynamic: '动态' }[c] || c)
const getCatType = (c) => ({ news: '', guide: 'success', notice: 'danger', dynamic: 'warning' }[c])
const formatDate = (d) => d ? dayjs(d).format('YYYY-MM-DD') : ''
</script>

<style lang="scss" scoped>
.page-header { padding: 32px 0 16px; h1 { font-size: 28px; color: var(--primary); } }
.main-layout { display: grid; grid-template-columns: 1fr 280px; gap: 24px; }
.article-card {
  display: flex; gap: 20px; padding: 20px; border-bottom: 1px solid #f0f0f0; transition: all 0.2s;
  &:hover { background: #fafafa; }
  .art-cover { width: 160px; height: 100px; object-fit: cover; border-radius: 8px; flex-shrink: 0; }
  .art-body { flex: 1; cursor: pointer; }
  .art-tags { display: flex; gap: 8px; margin-bottom: 8px; }
  .art-title { font-size: 18px; margin-bottom: 8px; &:hover { color: var(--primary); } }
  .art-summary { color: #888; font-size: 14px; line-height: 1.6; margin-bottom: 10px; }
  .art-meta { display: flex; gap: 16px; color: #bbb; font-size: 12px; span { display: flex; align-items: center; gap: 4px; } }
  .art-actions {
    display: flex;
    align-items: center;
    padding-left: 16px;
  }
}
.hot-item {
  display: flex; align-items: flex-start; gap: 10px; padding: 10px 0; border-bottom: 1px solid #f5f5f5; cursor: pointer;
  &:last-child { border-bottom: none; } &:hover .hot-title { color: var(--primary); }
  .hot-rank { width: 20px; height: 20px; border-radius: 4px; background: #ddd; color: #fff; font-size: 12px; font-weight: bold; display: flex; align-items: center; justify-content: center; flex-shrink: 0; &.top3 { background: var(--primary); } }
  .hot-content { flex: 1; }
  .hot-title { font-size: 13px; display: block; margin-bottom: 4px; }
  .hot-meta { font-size: 11px; color: #999; display: block; }
}
</style>
