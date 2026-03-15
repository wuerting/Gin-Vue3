<template>
  <div v-if="article" class="page-container article-detail">
    <div class="detail-layout">
      <article class="article-content">
        <div class="article-header">
          <el-tag :type="getCatType(article.category)">{{ getCatLabel(article.category) }}</el-tag>
          <h1>{{ article.title }}</h1>
          <div class="meta">
            <span>{{ formatDate(article.publish_at) }}</span>
            <span><el-icon><View /></el-icon> {{ article.view_count }}</span>
            <span v-if="article.author">作者：{{ article.author.nickname }}</span>
            <el-button 
              :type="isFavored ? 'danger' : 'default'" 
              size="small" 
              @click="toggleFavorite"
              style="margin-left: auto"
            >
              <el-icon><Star /></el-icon> {{ isFavored ? '已收藏' : '收藏' }}
            </el-button>
          </div>
          <img v-if="article.cover" :src="article.cover" class="article-cover" />
        </div>
        <div class="rich-content" v-html="article.content" />
      </article>

      <aside class="detail-sidebar">
        <!-- 相关资讯 -->
        <el-card v-if="related.length">
          <template #header><h3>相关资讯</h3></template>
          <div v-for="a in related" :key="a.id" class="related-item" @click="$router.push(`/articles/${a.id}`)">
            <img :src="a.cover || '/images/article-default.jpg'" class="rel-img" />
            <div class="rel-content">
              <span class="rel-title">{{ a.title }}</span>
              <span class="rel-meta">{{ formatDate(a.publish_at) }} <el-icon><View /></el-icon> {{ a.view_count }}</span>
            </div>
          </div>
        </el-card>
      </aside>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { View } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import { articleApi, favoriteApi } from '@/api/common'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const article = ref(null)
const related = ref([])
const isFavored = ref(false)

const loadArticle = async () => {
  const res = await articleApi.getDetail(route.params.id)
  article.value = res.data.article
  related.value = res.data.related || []
  checkFavorStatus()
}

onMounted(loadArticle)

watch(() => route.params.id, () => {
  loadArticle()
})

const checkFavorStatus = async () => {
  if (!userStore.isLoggedIn) {
    isFavored.value = false
    return
  }
  try {
    const res = await favoriteApi.getList('article')
    const articleId = parseInt(route.params.id)
    isFavored.value = res.data.some(item => item.id === articleId)
  } catch (error) {
    console.error('检查收藏状态失败:', error)
  }
}

const toggleFavorite = async () => {
  if (!userStore.isLoggedIn) {
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  try {
    const res = await favoriteApi.toggle({
      target_id: article.value.id,
      target_type: 'article'
    })
    isFavored.value = res.data.is_favored
    ElMessage.success(res.message)
  } catch (error) {
    ElMessage.error('操作失败，请稍后重试')
  }
}

const getCatLabel = (c) => ({ news: '新闻', guide: '攻略', notice: '公告', dynamic: '动态' }[c] || c)
const getCatType = (c) => ({ news: '', guide: 'success', notice: 'danger', dynamic: 'warning' }[c])
const formatDate = (d) => d ? dayjs(d).format('YYYY年MM月DD日') : ''
</script>

<style lang="scss" scoped>
.article-detail { padding: 32px 0; }
.detail-layout { display: grid; grid-template-columns: 1fr 280px; gap: 24px; }
.article-header {
  margin-bottom: 24px;
  h1 { font-size: 28px; margin: 12px 0 8px; line-height: 1.4; }
  .meta { display: flex; gap: 16px; color: #999; font-size: 13px; margin-bottom: 20px; align-items: center; span { display: flex; align-items: center; gap: 4px; } }
  .article-cover { width: 100%; max-height: 400px; object-fit: cover; border-radius: 12px; }
}
.related-item {
  display: flex; gap: 10px; padding: 10px 0; border-bottom: 1px solid #f5f5f5; cursor: pointer; align-items: flex-start;
  &:last-child { border: none; } &:hover .rel-title { color: var(--primary); }
  .rel-img { width: 60px; height: 40px; object-fit: cover; border-radius: 4px; flex-shrink: 0; }
  .rel-content { flex: 1; }
  .rel-title { font-size: 13px; display: block; margin-bottom: 4px; }
  .rel-meta { font-size: 11px; color: #999; display: block; }
}
</style>
