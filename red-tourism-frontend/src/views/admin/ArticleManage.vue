<template>
  <div>
    <div class="page-header">
      <h1>资讯管理</h1>
      <el-button type="primary" @click="$router.push('/admin/articles/create')">
        <el-icon><Plus /></el-icon> 发布资讯
      </el-button>
    </div>

    <el-card class="search-bar">
      <el-form inline>
        <el-form-item label="关键词">
          <el-input v-model="filters.keyword" clearable @change="load" />
        </el-form-item>
        <el-form-item label="分类">
          <el-select v-model="filters.category" clearable @change="load" style="width:120px">
            <el-option label="公告" value="notice" />
            <el-option label="新闻" value="news" />
            <el-option label="攻略" value="guide" />
            <el-option label="动态" value="dynamic" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="load">搜索</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card>
      <el-table :data="articles" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column label="封面" width="80">
          <template #default="{ row }">
            <el-image :src="row.cover" style="width:60px;height:40px;border-radius:4px" fit="cover" />
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" min-width="200" show-overflow-tooltip />
        <el-table-column label="分类" width="80">
          <template #default="{ row }">
            <el-tag :type="getCatType(row.category)" size="small">{{ getCatLabel(row.category) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="view_count" label="浏览量" width="80" />
        <el-table-column label="置顶" width="70">
          <template #default="{ row }">
            <el-switch :model-value="row.is_top" @change="toggleTop(row)" />
          </template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ getStatusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="$router.push(`/admin/articles/${row.id}/edit`)">编辑</el-button>
            <el-button
              v-if="userStore.isAdmin && row.status === 2"
              link
              type="success"
              @click="auditArticle(row, 1)"
            >
              审核通过
            </el-button>
            <el-button
              v-if="userStore.isAdmin && row.status === 2"
              link
              type="warning"
              @click="auditArticle(row, 0)"
            >
              驳回
            </el-button>
            <el-popconfirm title="确认删除？" @confirm="deleteArticle(row.id)">
              <template #reference>
                <el-button link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrap">
        <el-pagination v-model:current-page="page" :total="total" :page-size="10"
          layout="total, prev, pager, next" @current-change="load" />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { articleApi } from '@/api/common'
import { useUserStore } from '@/stores/user'

const loading = ref(false)
const articles = ref([])
const total = ref(0)
const page = ref(1)
const filters = reactive({ keyword: '', category: '' })
const userStore = useUserStore()

const load = async () => {
  loading.value = true
  try {
    const res = await articleApi.adminGetList({ page: page.value, ...filters })
    articles.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally { loading.value = false }
}

const toggleTop = async (row) => {
  await articleApi.adminUpdate(row.id, { ...row, is_top: !row.is_top })
  row.is_top = !row.is_top
}

const deleteArticle = async (id) => {
  await articleApi.adminDelete(id)
  ElMessage.success('删除成功')
  load()
}

const auditArticle = async (row, status) => {
  await articleApi.adminUpdate(row.id, { ...row, status })
  row.status = status
  ElMessage.success(status === 1 ? '审核通过并发布' : '已驳回')
}

const getCatLabel = (c) => ({ news: '新闻', guide: '攻略', notice: '公告', dynamic: '动态' }[c] || c)
const getCatType = (c) => ({ news: '', guide: 'success', notice: 'danger', dynamic: 'warning' }[c])
const getStatusText = (s) => ({ 0: '草稿/驳回', 1: '已发布', 2: '待审核' }[s] || '')
const getStatusType = (s) => ({ 0: 'info', 1: 'success', 2: 'warning' }[s] || 'info')

onMounted(load)
</script>

<style lang="scss" scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; h1 { font-size: 20px; font-weight: bold; } }
.search-bar { margin-bottom: 16px; }
</style>
