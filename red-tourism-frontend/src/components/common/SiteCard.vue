<template>
  <div class="site-card hover-card" @click="$emit('click')">
    <div class="site-cover">
      <img :src="site.cover || '/images/site-default.jpg'" :alt="site.name" />
      <div class="site-overlay">
        <span class="category-badge" v-if="site.category">{{ site.category.name }}</span>
        <span class="top-badge" v-if="site.is_top">推荐</span>
      </div>
    </div>
    <div class="site-info">
      <h3 class="site-name">{{ site.name }}</h3>
      <p class="site-addr">
        <el-icon><Location /></el-icon>
        {{ site.district?.name }} · {{ site.address }}
      </p>
      <div class="site-meta">
        <div class="rating">
          <el-rate
            :model-value="site.avg_rating"
            disabled
            :max="5"
            size="small"
            color="#f39c12"
          />
          <span class="rating-num">{{ site.avg_rating?.toFixed(1) }}</span>
        </div>
        <div class="stats">
          <span><el-icon><View /></el-icon> {{ formatNum(site.view_count) }}</span>
          <span><el-icon><Star /></el-icon> {{ formatNum(site.favor_count) }}</span>
        </div>
      </div>
      <div class="site-tags" v-if="site.tags?.length">
        <el-tag
          v-for="tag in site.tags.slice(0, 3)"
          :key="tag.id"
          size="small"
          type="danger"
          effect="light"
        >{{ tag.name }}</el-tag>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({ site: { type: Object, required: true } })
defineEmits(['click'])

const formatNum = (n) => n >= 10000 ? (n / 10000).toFixed(1) + 'w' : n || 0
</script>

<style lang="scss" scoped>
.site-card {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0,0,0,0.08);
  cursor: pointer;
}

.site-cover {
  position: relative;
  height: 180px;
  img { width: 100%; height: 100%; object-fit: cover; }
  .site-overlay {
    position: absolute;
    top: 10px;
    left: 10px;
    display: flex;
    gap: 6px;
  }
  .category-badge {
    background: rgba(192,57,43,0.9);
    color: #fff;
    padding: 2px 10px;
    border-radius: 20px;
    font-size: 12px;
  }
  .top-badge {
    background: #f39c12;
    color: #fff;
    padding: 2px 8px;
    border-radius: 20px;
    font-size: 12px;
  }
}

.site-info {
  padding: 14px;
  .site-name {
    font-size: 16px;
    font-weight: bold;
    margin-bottom: 6px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .site-addr {
    display: flex;
    align-items: center;
    gap: 4px;
    color: #999;
    font-size: 12px;
    margin-bottom: 10px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}

.site-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  .rating { display: flex; align-items: center; gap: 4px; .rating-num { font-size: 13px; color: #f39c12; } }
  .stats { display: flex; gap: 10px; color: #bbb; font-size: 12px; span { display: flex; align-items: center; gap: 3px; } }
}

.site-tags {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
</style>
