<template>
  <div class="home">
    <!-- Hero Banner -->
    <section class="hero-banner">
      <el-carousel height="500px" :interval="5000" arrow="always">
        <el-carousel-item v-for="banner in banners" :key="banner.id">
          <div class="banner-item" :style="{ backgroundImage: `url(${banner.image})` }">
            <div class="banner-mask">
              <h1 class="banner-title">{{ banner.title }}</h1>
              <p class="banner-sub">传承红色基因 · 弘扬长征精神</p>
              <el-button type="primary" size="large" @click="handleBannerClick(banner)">
                立即探索
              </el-button>
            </div>
          </div>
        </el-carousel-item>
      </el-carousel>
    </section>

    <!-- 分类入口 -->
    <section class="section category-section">
      <div class="page-container">
        <h2 class="section-title">探索分类</h2>
        <div class="category-grid">
          <div
            v-for="cat in categories"
            :key="cat.id"
            class="category-card hover-card"
            :style="{ borderColor: cat.color }"
            @click="$router.push({ path: '/sites', query: { category_id: cat.id } })"
          >
            <div class="cat-icon" :style="{ background: cat.color }">
              <el-icon size="28"><MapLocation /></el-icon>
            </div>
            <span class="cat-name">{{ cat.name }}</span>
          </div>
        </div>
      </div>
    </section>

    <!-- 推荐基地 -->
    <section class="section bg-white">
      <div class="page-container">
        <div class="section-header">
          <h2 class="section-title">热门基地推荐</h2>
          <router-link to="/sites" class="view-all">查看全部 →</router-link>
        </div>
        <div class="site-grid">
          <SiteCard
            v-for="site in recommendSites"
            :key="site.id"
            :site="site"
            @click="$router.push(`/sites/${site.id}`)"
          />
        </div>
      </div>
    </section>

    <!-- 精品路线 -->
    <section class="section">
      <div class="page-container">
        <div class="section-header">
          <h2 class="section-title">精品线路</h2>
          <router-link to="/routes" class="view-all">查看全部 →</router-link>
        </div>
        <div class="route-grid">
          <div
            v-for="route in routes"
            :key="route.id"
            class="route-card hover-card"
            @click="$router.push(`/routes/${route.id}`)"
          >
            <div class="route-cover">
              <img :src="route.cover || '/images/route-default.jpg'" :alt="route.name" />
              <span class="route-days">{{ route.days }}天</span>
              <span class="route-theme">{{ route.theme }}</span>
            </div>
            <div class="route-info">
              <h3>{{ route.name }}</h3>
              <p>{{ route.description }}</p>
              <div class="route-meta">
                <span><el-icon><Van /></el-icon> {{ route.transport }}</span>
                <span><el-icon><View /></el-icon> {{ route.view_count }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 最新资讯 -->
    <section class="section bg-white">
      <div class="page-container">
        <div class="section-header">
          <h2 class="section-title">红色资讯</h2>
          <router-link to="/articles" class="view-all">查看全部 →</router-link>
        </div>
        <div class="article-list">
          <div
            v-for="article in articles"
            :key="article.id"
            class="article-item"
            @click="$router.push(`/articles/${article.id}`)"
          >
            <img :src="article.cover || '/images/article-default.jpg'" class="article-cover" />
            <div class="article-info">
              <div class="article-tag">
                <el-tag :type="getCategoryType(article.category)" size="small">
                  {{ getCategoryLabel(article.category) }}
                </el-tag>
                <span v-if="article.is_top" class="top-badge">置顶</span>
              </div>
              <h3>{{ article.title }}</h3>
              <p class="article-summary">{{ article.summary }}</p>
              <div class="article-meta">
                <span>{{ formatDate(article.publish_at) }}</span>
                <span><el-icon><View /></el-icon> {{ article.view_count }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 活动预告 -->
    <section class="section red-gradient" v-if="activities.length">
      <div class="page-container">
        <div class="section-header">
          <h2 class="section-title" style="color:#fff">近期活动</h2>
          <router-link to="/activities" class="view-all" style="color:rgba(255,255,255,0.8)">查看全部 →</router-link>
        </div>
        <div class="activity-grid">
          <div
            v-for="act in activities"
            :key="act.id"
            class="activity-card"
            @click="$router.push(`/activities/${act.id}`)"
          >
            <div class="act-date">
              <span class="day">{{ formatDay(act.start_at) }}</span>
              <span class="month">{{ formatMonth(act.start_at) }}</span>
            </div>
            <div class="act-info">
              <h3>{{ act.title }}</h3>
              <p>{{ act.site?.name }}</p>
              <div class="act-badge" v-if="act.is_booking">
                <el-tag type="warning" size="small">可报名</el-tag>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 地图入口 -->
    <section class="map-entrance" @click="$router.push('/map')">
      <div class="map-content">
        <el-icon size="48" class="map-icon"><Location /></el-icon>
        <h2>地图导览</h2>
        <p>在地图上探索遵义所有红色旅游基地，一键规划您的红色之旅</p>
        <el-button type="primary" size="large">打开地图</el-button>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import dayjs from 'dayjs'
import { commonApi, routeApi, articleApi, activityApi } from '@/api/common'
import { siteApi } from '@/api/site'
import SiteCard from '@/components/common/SiteCard.vue'

const router = useRouter()
const banners = ref([])
const categories = ref([])
const recommendSites = ref([])
const routes = ref([])
const articles = ref([])
const activities = ref([])

onMounted(async () => {
  try {
    const [b, c, s, r, a, act] = await Promise.all([
      commonApi.getBanners(),
      commonApi.getCategories(),
      siteApi.getRecommend(),
      routeApi.getList({ page: 1, page_size: 3 }),
      articleApi.getList({ page: 1, page_size: 4 }),
      activityApi.getList({ page: 1, page_size: 3 }),
    ])
    banners.value = b.data || []
    categories.value = c.data || []
    recommendSites.value = s.data || []
    routes.value = r.data?.list || []
    articles.value = a.data?.list || []
    activities.value = act.data?.list || []
  } catch (e) {
    console.error(e)
  }
})

const handleBannerClick = (banner) => {
  const id = banner.link_id
  if (id && id > 0) {
    if (banner.link_type === 'site') router.push(`/sites/${id}`)
    else if (banner.link_type === 'route') router.push(`/routes/${id}`)
    else if (banner.link_type === 'article') router.push(`/articles/${id}`)
    else if (banner.link_type === 'url' && banner.link) window.open(banner.link, '_blank')
    else router.push('/sites')
  } else {
    if (banner.link_type === 'site') router.push('/sites')
    else if (banner.link_type === 'route') router.push('/routes')
    else if (banner.link_type === 'article') router.push('/articles')
    else router.push('/sites')
  }
}

const getCategoryLabel = (cat) => ({ news: '新闻', guide: '攻略', notice: '公告', dynamic: '动态' }[cat] || cat)
const getCategoryType = (cat) => ({ news: '', guide: 'success', notice: 'danger', dynamic: 'warning' }[cat] || '')
const formatDate = (d) => d ? dayjs(d).format('MM-DD') : ''
const formatDay = (d) => d ? dayjs(d).format('DD') : '--'
const formatMonth = (d) => d ? dayjs(d).format('MM月') : '--'
</script>

<style lang="scss" scoped>
.hero-banner {
  .banner-item {
    width: 100%;
    height: 100%;
    background-size: cover;
    background-position: center;
    position: relative;
  }
  .banner-mask {
    position: absolute;
    inset: 0;
    background: linear-gradient(to right, rgba(0,0,0,0.65) 0%, rgba(0,0,0,0.2) 60%, transparent 100%);
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding: 60px 120px;
  }
  .banner-title { font-size: 42px; color: #fff; font-weight: bold; margin-bottom: 12px; text-shadow: 0 2px 8px rgba(0,0,0,0.5); }
  .banner-sub { font-size: 18px; color: rgba(255,255,255,0.9); margin-bottom: 32px; letter-spacing: 3px; }
}

.section {
  padding: 60px 0;
  &.bg-white { background: #fff; }
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 32px;
  .view-all { color: #c0392b; font-size: 14px; &:hover { text-decoration: underline; } }
}

.section-title {
  font-size: 26px;
  font-weight: bold;
  color: var(--text);
  position: relative;
  padding-left: 16px;
  &::before {
    content: '';
    position: absolute;
    left: 0;
    top: 50%;
    transform: translateY(-50%);
    width: 4px;
    height: 24px;
    background: var(--primary);
    border-radius: 2px;
  }
}

.category-section {
  background: linear-gradient(180deg, #fff 0%, #f5f5f5 100%);
}

.category-grid {
  display: grid;
  grid-template-columns: repeat(8, 1fr);
  gap: 16px;
}

.category-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  padding: 20px 8px;
  background: #fff;
  border-radius: 12px;
  border: 2px solid transparent;
  cursor: pointer;
  transition: all 0.2s;
  &:hover { transform: translateY(-4px); box-shadow: 0 8px 24px rgba(0,0,0,0.12); }
  .cat-icon {
    width: 56px;
    height: 56px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #fff;
  }
  .cat-name { font-size: 13px; color: #333; text-align: center; }
}

.site-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}

.route-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px;
}

.route-card {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: var(--shadow);
  cursor: pointer;
  .route-cover {
    position: relative;
    height: 180px;
    img { width: 100%; height: 100%; object-fit: cover; }
    .route-days {
      position: absolute;
      top: 12px;
      left: 12px;
      background: rgba(192,57,43,0.9);
      color: #fff;
      padding: 2px 10px;
      border-radius: 20px;
      font-size: 13px;
    }
    .route-theme {
      position: absolute;
      top: 12px;
      right: 12px;
      background: rgba(0,0,0,0.6);
      color: #fff;
      padding: 2px 10px;
      border-radius: 20px;
      font-size: 13px;
    }
  }
  .route-info {
    padding: 16px;
    h3 { font-size: 16px; margin-bottom: 8px; }
    p { color: #888; font-size: 13px; margin-bottom: 12px; }
  }
  .route-meta {
    display: flex;
    gap: 16px;
    color: #999;
    font-size: 13px;
    span { display: flex; align-items: center; gap: 4px; }
  }
}

.article-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.article-item {
  display: flex;
  gap: 20px;
  padding: 16px;
  border-radius: 12px;
  background: #f9f9f9;
  cursor: pointer;
  transition: all 0.2s;
  &:hover { background: #fff; box-shadow: var(--shadow); }

  .article-cover {
    width: 140px;
    height: 90px;
    object-fit: cover;
    border-radius: 8px;
    flex-shrink: 0;
  }
  .article-info { flex: 1; }
  .article-tag { display: flex; align-items: center; gap: 8px; margin-bottom: 8px; }
  .top-badge { background: #c0392b; color: #fff; font-size: 11px; padding: 1px 6px; border-radius: 3px; }
  h3 { font-size: 16px; margin-bottom: 6px; }
  .article-summary { color: #888; font-size: 13px; }
  .article-meta { display: flex; gap: 16px; color: #aaa; font-size: 12px; margin-top: 8px; span { display: flex; align-items: center; gap: 4px; } }
}

.activity-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
}

.activity-card {
  background: rgba(255,255,255,0.12);
  border: 1px solid rgba(255,255,255,0.2);
  border-radius: 12px;
  padding: 20px;
  display: flex;
  gap: 16px;
  cursor: pointer;
  transition: all 0.2s;
  &:hover { background: rgba(255,255,255,0.2); }
  .act-date {
    display: flex;
    flex-direction: column;
    align-items: center;
    background: rgba(255,255,255,0.15);
    border-radius: 8px;
    padding: 8px 12px;
    .day { font-size: 28px; font-weight: bold; color: #fff; line-height: 1; }
    .month { font-size: 12px; color: rgba(255,255,255,0.7); }
  }
  .act-info {
    flex: 1;
    h3 { font-size: 15px; color: #fff; margin-bottom: 6px; }
    p { font-size: 13px; color: rgba(255,255,255,0.7); margin-bottom: 8px; }
  }
}

.map-entrance {
  height: 300px;
  background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  &:hover .map-content { transform: scale(1.02); }
  .map-content {
    text-align: center;
    transition: transform 0.3s;
    h2 { font-size: 28px; color: #fff; margin: 16px 0 8px; }
    p { color: rgba(255,255,255,0.7); font-size: 14px; margin-bottom: 24px; }
    .map-icon { color: #e74c3c; }
  }
}
</style>
