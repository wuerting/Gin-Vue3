<template>
  <div v-if="site" class="site-detail">
    <!-- 顶部图片 -->
    <div class="cover-section">
      <img :src="site.cover || '/images/site-default.jpg'" class="cover-img" />
      <div class="cover-overlay">
        <div class="breadcrumb">
          <router-link to="/">首页</router-link> / <router-link to="/sites">基地探索</router-link> / {{ site.name }}
        </div>
        <h1>{{ site.name }}</h1>
        <p class="subtitle">{{ site.subtitle }}</p>
        <div class="cover-meta">
          <el-tag type="danger">{{ site.category?.name }}</el-tag>
          <el-tag>{{ site.district?.name }}</el-tag>
          <span class="rating-info">
            <el-rate :model-value="site.avg_rating" disabled color="#f39c12" size="small" />
            {{ site.avg_rating?.toFixed(1) }} ({{ site.comment_count }}条评论)
          </span>
        </div>
      </div>
    </div>

    <div class="page-container">
      <div class="detail-layout">
        <!-- 主内容 -->
        <div class="main-content">
          <!-- 基本信息 -->
          <el-card class="info-card">
            <template #header><h2>基地简介</h2></template>
            <p class="description">{{ site.description }}</p>
          </el-card>

          <!-- 360°全景漫游 -->
          <el-card class="info-card" v-if="site.panorama_url">
            <template #header>
              <h2><el-icon><View /></el-icon> 360°全景漫游</h2>
            </template>
            <PanoramaViewer :image-url="site.panorama_url" />
          </el-card>

          <!-- 历史背景 -->
          <el-card class="info-card" v-if="site.history">
            <template #header>
              <h2><el-icon><Medal /></el-icon> 历史背景</h2>
            </template>
            <div class="rich-content" v-html="site.history" />
          </el-card>

          <!-- 宣传视频 -->
          <el-card class="info-card" v-if="site.video_url">
            <template #header>
              <h2><el-icon><VideoPlay /></el-icon> 宣传视频</h2>
            </template>
            <div class="video-container">
              <video
                :src="site.video_url"
                controls
                preload="metadata"
                style="width: 100%; border-radius: 8px;"
              >
                您的浏览器不支持视频播放
              </video>
            </div>
          </el-card>

          <!-- 图集 -->
          <el-card class="info-card" v-if="site.images?.length">
            <template #header><h2>基地图集</h2></template>
            <div class="image-gallery">
              <el-image
                v-for="img in site.images"
                :key="img.id"
                :src="img.url"
                fit="cover"
                class="gallery-img"
                :preview-src-list="site.images.map(i => i.url)"
              />
            </div>
          </el-card>

          <!-- 标签 -->
          <div class="tag-list" v-if="site.tags?.length">
            <el-tag v-for="tag in site.tags" :key="tag.id" type="danger" effect="plain">
              {{ tag.name }}
            </el-tag>
          </div>

          <!-- 评论区 -->
          <el-card class="info-card comment-section">
            <template #header>
              <div class="comment-header">
                <h2>游客评价</h2>
                <el-button type="primary" size="small" @click="showCommentForm = true" v-if="userStore.isLoggedIn">
                  写评价
                </el-button>
              </div>
            </template>

            <!-- 评分统计 -->
            <div class="rating-overview">
              <div class="avg-score">{{ site.avg_rating?.toFixed(1) }}</div>
              <el-rate :model-value="site.avg_rating" disabled size="large" color="#f39c12" />
              <span class="comment-count">{{ site.comment_count }} 条评价</span>
            </div>

            <!-- 评论列表 -->
            <div class="comment-list">
              <div v-for="comment in comments" :key="comment.id" class="comment-item">
                <el-avatar :src="comment.user?.avatar" :size="40">
                  {{ comment.user?.nickname?.[0] }}
                </el-avatar>
                <div class="comment-body">
                  <div class="comment-user">
                    <span class="username">{{ comment.user?.nickname }}</span>
                    <el-rate :model-value="comment.rating" disabled size="small" color="#f39c12" />
                    <span class="comment-time">{{ formatDate(comment.created_at) }}</span>
                  </div>
                  <p class="comment-text">{{ comment.content }}</p>
                </div>
              </div>
              <div class="empty-state" v-if="!comments.length">暂无评价，快来第一个评价吧！</div>
            </div>

            <!-- 分页 -->
            <div class="pagination-wrap" v-if="commentTotal > 10">
              <el-pagination
                v-model:current-page="commentPage"
                :total="commentTotal"
                :page-size="10"
                layout="prev, pager, next"
                @current-change="loadComments"
              />
            </div>
          </el-card>
        </div>

        <!-- 侧边栏 -->
        <aside class="sidebar">
          <!-- 实用信息 -->
          <el-card class="info-card">
            <template #header><h3>实用信息</h3></template>
            <ul class="info-list">
              <li v-if="site.address"><el-icon><Location /></el-icon> {{ site.address }}</li>
              <li v-if="site.open_time"><el-icon><Clock /></el-icon> {{ site.open_time }}</li>
              <li v-if="site.phone"><el-icon><Phone /></el-icon> {{ site.phone }}</li>
              <li v-if="site.ticket_info"><el-icon><Ticket /></el-icon> {{ site.ticket_info }}</li>
              <li v-if="site.is_booking" class="booking-tip">
                <el-tag type="warning">需提前预约</el-tag>
              </li>
            </ul>
          </el-card>

          <!-- 交通信息 -->
          <el-card class="info-card" v-if="site.transport">
            <template #header><h3>交通指南</h3></template>
            <p class="transport-text">{{ site.transport }}</p>
          </el-card>

          <!-- 操作按钮 -->
          <div class="action-btns">
            <el-button
              :type="isFavored ? 'danger' : 'default'"
              :icon="isFavored ? 'StarFilled' : 'Star'"
              @click="toggleFavorite"
            >
              {{ isFavored ? '已收藏' : '收藏基地' }}
            </el-button>
            <el-button
              type="primary"
              @click="openMap"
            >
              <el-icon><MapLocation /></el-icon>
              导航前往
            </el-button>
          </div>

          <!-- 周边基地 -->
          <el-card class="info-card" v-if="nearby.length">
            <template #header><h3>周边基地</h3></template>
            <div
              v-for="n in nearby"
              :key="n.id"
              class="nearby-item"
              @click="$router.push(`/sites/${n.id}`)"
            >
              <img :src="n.cover || '/images/site-default.jpg'" class="nearby-img" />
              <div class="nearby-info">
                <span class="nearby-name">{{ n.name }}</span>
                <span class="nearby-dist">{{ n.district?.name }}</span>
              </div>
            </div>
          </el-card>
        </aside>
      </div>
    </div>

    <!-- 写评价弹窗 -->
    <el-dialog v-model="showCommentForm" title="写评价" width="500px">
      <el-form :model="commentForm" label-width="60px">
        <el-form-item label="评分">
          <el-rate v-model="commentForm.rating" :max="5" color="#f39c12" />
        </el-form-item>
        <el-form-item label="内容">
          <el-input
            v-model="commentForm.content"
            type="textarea"
            :rows="4"
            placeholder="分享您的游览体验（5-500字）"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCommentForm = false" :disabled="commentSubmitting">取消</el-button>
        <el-button type="primary" @click="submitComment" :loading="commentSubmitting">提交评价</el-button>
      </template>
    </el-dialog>
  </div>

  <div v-else-if="notFound" class="not-found page-container">
    <el-empty description="基地不存在" />
    <router-link to="/sites"><el-button type="primary">返回基地列表</el-button></router-link>
  </div>

  <div v-else class="loading-page">
    <el-skeleton :rows="10" animated />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { siteApi } from '@/api/site'
import { commentApi, favoriteApi } from '@/api/common'
import { useUserStore } from '@/stores/user'
import PanoramaViewer from '@/components/common/PanoramaViewer.vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const site = ref(null)
const notFound = ref(false)
const nearby = ref([])
const isFavored = ref(false)
const comments = ref([])
const commentTotal = ref(0)
const commentPage = ref(1)
const showCommentForm = ref(false)
const commentSubmitting = ref(false)
const commentForm = reactive({ rating: 5, content: '' })

const loadSite = async () => {
  try {
    const res = await siteApi.getDetail(route.params.id)
    site.value = res.data.site
    isFavored.value = res.data.is_favored
    nearby.value = res.data.nearby || []
    loadComments()
  } catch {
    notFound.value = true
  }
}

onMounted(loadSite)

watch(() => route.params.id, () => {
  loadSite()
})

const loadComments = async () => {
  const res = await commentApi.getList({
    target_id: route.params.id,
    target_type: 'site',
    page: commentPage.value,
  })
  comments.value = res.data?.list || []
  commentTotal.value = res.data?.total || 0
}

const toggleFavorite = async () => {
  if (!userStore.isLoggedIn) {
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  const res = await favoriteApi.toggle({ target_id: site.value.id, target_type: 'site' })
  isFavored.value = res.data.is_favored
  ElMessage.success(res.message)
}

const submitComment = async () => {
  if (!commentForm.content || commentForm.content.length < 5) {
    ElMessage.warning('评价内容不少于5字')
    return
  }
  if (!userStore.isLoggedIn) {
    ElMessage.warning('请先登录后再评价')
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  commentSubmitting.value = true
  try {
    await commentApi.create({
      target_id: Number(site.value.id),
      target_type: 'site',
      rating: commentForm.rating,
      content: commentForm.content,
    })
    ElMessage.success('评价发布成功！')
    showCommentForm.value = false
    commentForm.content = ''
    commentForm.rating = 5
    await loadComments()
    // 刷新基地评分信息
    const res = await siteApi.getDetail(route.params.id)
    site.value = res.data.site
  } catch (err) {
    ElMessage.error(err?.message || '评价发布失败，请稍后重试')
  } finally {
    commentSubmitting.value = false
  }
}

const openMap = () => {
  const { longitude, latitude, name } = site.value
  window.open(`https://uri.amap.com/marker?position=${longitude},${latitude}&name=${encodeURIComponent(name)}`)
}

const formatDate = (d) => dayjs(d).format('YYYY-MM-DD HH:mm')
</script>

<style lang="scss" scoped>
.cover-section {
  position: relative;
  height: 380px;
  .cover-img { width: 100%; height: 100%; object-fit: cover; }
  .cover-overlay {
    position: absolute;
    inset: 0;
    background: linear-gradient(to top, rgba(0,0,0,0.75) 0%, rgba(0,0,0,0.2) 60%, transparent 100%);
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
    padding: 40px 80px;
    color: #fff;
    .breadcrumb { font-size: 13px; color: rgba(255,255,255,0.7); margin-bottom: 8px; a { color: rgba(255,255,255,0.7); &:hover { color: #fff; } } }
    h1 { font-size: 36px; margin-bottom: 6px; }
    .subtitle { font-size: 16px; color: rgba(255,255,255,0.8); margin-bottom: 12px; }
    .cover-meta { display: flex; align-items: center; gap: 12px; }
    .rating-info { display: flex; align-items: center; gap: 6px; font-size: 13px; }
  }
}

.detail-layout {
  display: grid;
  grid-template-columns: 1fr 320px;
  gap: 24px;
  padding: 24px 0;
}

.info-card {
  margin-bottom: 20px;
  :deep(.el-card__header) { h2, h3 { font-size: 18px; font-weight: bold; display: flex; align-items: center; gap: 8px; } }
}

.description { color: #555; line-height: 1.8; font-size: 15px; }

.image-gallery {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px;
  .gallery-img { width: 100%; height: 100px; border-radius: 6px; }
}

.comment-header { display: flex; justify-content: space-between; align-items: center; }
.rating-overview { display: flex; align-items: center; gap: 16px; padding: 16px; background: #fafafa; border-radius: 8px; margin-bottom: 20px; }
.avg-score { font-size: 48px; font-weight: bold; color: #f39c12; line-height: 1; }
.comment-count { color: #999; font-size: 14px; }

.comment-item {
  display: flex;
  gap: 14px;
  padding: 16px 0;
  border-bottom: 1px solid #f0f0f0;
  &:last-child { border-bottom: none; }
  .comment-body { flex: 1; }
  .comment-user { display: flex; align-items: center; gap: 10px; margin-bottom: 8px; }
  .username { font-weight: bold; font-size: 14px; }
  .comment-time { color: #bbb; font-size: 12px; }
  .comment-text { color: #444; font-size: 14px; line-height: 1.6; }
}

.info-list {
  list-style: none;
  li {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 10px 0;
    border-bottom: 1px solid #f5f5f5;
    color: #555;
    font-size: 14px;
    &:last-child { border-bottom: none; }
    .el-icon { color: #c0392b; flex-shrink: 0; margin-top: 2px; }
  }
}

.transport-text { color: #555; font-size: 14px; line-height: 1.8; }

.action-btns {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 16px;
  width: 100%;
  padding: 0;
  margin: 0 0 16px 0;
  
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

.nearby-item {
  display: flex;
  gap: 10px;
  padding: 10px 0;
  border-bottom: 1px solid #f5f5f5;
  cursor: pointer;
  &:last-child { border-bottom: none; }
  &:hover .nearby-name { color: var(--primary); }
  .nearby-img { width: 60px; height: 45px; object-fit: cover; border-radius: 6px; }
  .nearby-info { display: flex; flex-direction: column; gap: 4px; }
  .nearby-name { font-size: 14px; font-weight: 500; }
  .nearby-dist { font-size: 12px; color: #999; }
}

.loading-page { padding: 40px; }
.not-found { text-align: center; padding: 60px 0; }

/* 侧边栏样式 */
.sidebar {
  width: 100%;
  max-width: 320px;
  padding: 0;
  margin: 0;
}

/* 确保操作按钮区域在侧边栏中正确对齐 */
.sidebar .action-btns {
  width: 100%;
  box-sizing: border-box;
}
</style>
