<template>
  <div>
    <h2 class="section-title">我的评价</h2>
    <div v-loading="loading" class="comment-list">
      <div v-for="c in comments" :key="c.id" class="comment-card">
        <div class="comment-header">
          <el-rate :model-value="c.rating" disabled size="small" color="#f39c12" />
          <el-tag size="small">{{ c.target_type }}</el-tag>
          <span class="comment-time">{{ formatDate(c.created_at) }}</span>
          <el-popconfirm title="确认删除评价？" @confirm="deleteComment(c.id)">
            <template #reference>
              <el-button link type="danger" size="small">删除</el-button>
            </template>
          </el-popconfirm>
        </div>
        <p class="comment-content">{{ c.content }}</p>
      </div>
      <div v-if="!comments.length && !loading" class="empty-state">
        <el-empty description="还没有发表评价" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import dayjs from 'dayjs'
import { ElMessage } from 'element-plus'
import { commentApi } from '@/api/common'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const loading = ref(false)
const comments = ref([])

const load = async () => {
  loading.value = true
  try {
    const res = await commentApi.getMine({ page: 1, page_size: 50 })
    comments.value = res.data?.list || []
  } finally { loading.value = false }
}

const deleteComment = async (id) => {
  await commentApi.delete(id)
  ElMessage.success('已删除')
  load()
}

const formatDate = (d) => dayjs(d).format('YYYY-MM-DD HH:mm')
onMounted(load)
</script>

<style lang="scss" scoped>
.section-title { font-size: 18px; font-weight: bold; margin-bottom: 20px; }
.comment-list { display: flex; flex-direction: column; gap: 16px; }
.comment-card { padding: 16px; border: 1px solid #f0f0f0; border-radius: 8px; }
.comment-header { display: flex; align-items: center; gap: 12px; margin-bottom: 10px; .comment-time { color: #bbb; font-size: 12px; margin-left: auto; } }
.comment-content { color: #555; font-size: 14px; line-height: 1.6; }
</style>
