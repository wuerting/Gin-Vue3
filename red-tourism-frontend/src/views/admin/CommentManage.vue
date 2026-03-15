<template>
  <div>
    <div class="page-header">
      <h1>评论管理</h1>
    </div>

    <el-card class="search-bar">
      <el-form inline>
        <el-form-item label="状态">
          <el-select v-model="filters.status" clearable @change="load" style="width:120px">
            <el-option label="已显示" value="1" />
            <el-option label="已隐藏" value="0" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="load">搜索</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card>
      <el-table :data="comments" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column label="用户" width="120">
          <template #default="{ row }">{{ row.user?.nickname }}</template>
        </el-table-column>
        <el-table-column label="内容" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">{{ row.content }}</template>
        </el-table-column>
        <el-table-column label="评分" width="120">
          <template #default="{ row }">
            <el-rate :model-value="row.rating" disabled size="small" color="#f39c12" />
          </template>
        </el-table-column>
        <el-table-column label="类型" width="80">
          <template #default="{ row }">{{ row.target_type }}</template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'">
              {{ row.status === 1 ? '显示' : '隐藏' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button link :type="row.status === 1 ? 'warning' : 'success'" @click="toggleStatus(row)">
              {{ row.status === 1 ? '隐藏' : '显示' }}
            </el-button>
            <el-popconfirm title="确认删除？" @confirm="deleteComment(row.id)">
              <template #reference>
                <el-button link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination-wrap">
        <el-pagination v-model:current-page="page" :total="total" :page-size="20"
          layout="total, prev, pager, next" @current-change="load" />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { commentApi } from '@/api/common'

const loading = ref(false)
const comments = ref([])
const total = ref(0)
const page = ref(1)
const filters = reactive({ status: '' })

const load = async () => {
  loading.value = true
  try {
    const res = await commentApi.adminGetList({ page: page.value, ...filters })
    comments.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally { loading.value = false }
}

const toggleStatus = async (row) => {
  const newStatus = row.status === 1 ? 0 : 1
  await commentApi.adminUpdateStatus(row.id, newStatus)
  row.status = newStatus
  ElMessage.success('操作成功')
}

const deleteComment = async (id) => {
  await commentApi.delete(id)
  ElMessage.success('删除成功')
  load()
}

onMounted(load)
</script>

<style lang="scss" scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; h1 { font-size: 20px; font-weight: bold; } }
.search-bar { margin-bottom: 16px; }
</style>
