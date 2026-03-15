<template>
  <div>
    <div class="page-header">
      <h1>基地管理</h1>
      <el-button type="primary" @click="$router.push('/admin/sites/create')">
        <el-icon><Plus /></el-icon> 新增基地
      </el-button>
    </div>

    <!-- 搜索栏 -->
    <el-card class="search-bar">
      <el-form inline>
        <el-form-item label="关键词">
          <el-input v-model="filters.keyword" placeholder="基地名称" clearable @change="load" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filters.status" clearable @change="load" style="width:120px">
            <el-option label="已上架" value="1" />
            <el-option label="已下架" value="0" />
            <el-option label="待审核" value="2" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="load">搜索</el-button>
          <el-button @click="resetFilters">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 数据表格 -->
    <el-card>
      <el-table :data="sites" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column label="封面" width="80">
          <template #default="{ row }">
            <el-image :src="row.cover" style="width:60px;height:40px;border-radius:4px" fit="cover" />
          </template>
        </el-table-column>
        <el-table-column prop="name" label="基地名称" min-width="150" show-overflow-tooltip />
        <el-table-column label="区县" width="100">
          <template #default="{ row }">{{ row.district?.name }}</template>
        </el-table-column>
        <el-table-column label="分类" width="110">
          <template #default="{ row }">{{ row.category?.name }}</template>
        </el-table-column>
        <el-table-column prop="view_count" label="浏览量" width="80" sortable />
        <el-table-column prop="avg_rating" label="评分" width="80">
          <template #default="{ row }">
            <el-rate :model-value="row.avg_rating" disabled size="small" color="#f39c12" />
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ getStatusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="推荐" width="70">
          <template #default="{ row }">
            <el-switch :model-value="row.is_top" @change="toggleTop(row)" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="$router.push(`/admin/sites/${row.id}/edit`)">编辑</el-button>
            <el-button
              v-if="userStore.isAdmin && row.status !== 2"
              link
              :type="row.status === 1 ? 'warning' : 'success'"
              @click="toggleStatus(row)"
            >
              {{ row.status === 1 ? '下架' : '上架' }}
            </el-button>
            <el-button
              v-if="userStore.isAdmin && row.status === 2"
              link
              type="success"
              @click="toggleStatus(row, 1)"
            >
              审核通过
            </el-button>
            <el-button
              v-if="userStore.isAdmin && row.status === 2"
              link
              type="warning"
              @click="toggleStatus(row, 0)"
            >
              驳回
            </el-button>
            <el-button
              v-if="!userStore.isAdmin && row.status !== 2"
              link
              type="warning"
              @click="toggleStatus(row, 2)"
            >
              提交审核
            </el-button>
            <el-popconfirm title="确认删除？删除后不可恢复" @confirm="deleteSite(row.id)">
              <template #reference>
                <el-button link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrap">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          layout="total, sizes, prev, pager, next"
          @current-change="load"
          @size-change="load"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { siteApi } from '@/api/site'
import { useUserStore } from '@/stores/user'

const loading = ref(false)
const sites = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const filters = reactive({ keyword: '', status: '' })
const userStore = useUserStore()

const load = async () => {
  loading.value = true
  try {
    const res = await siteApi.adminGetList({ page: page.value, page_size: pageSize.value, ...filters })
    sites.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally { loading.value = false }
}

const resetFilters = () => {
  filters.keyword = ''
  filters.status = ''
  load()
}

const toggleStatus = async (row, targetStatus = null) => {
  const newStatus = targetStatus ?? (row.status === 1 ? 0 : 1)
  await siteApi.adminUpdateStatus(row.id, newStatus)
  row.status = newStatus
  ElMessage.success(
    newStatus === 1 ? '审核通过并上架' : newStatus === 0 ? '已驳回/下架' : '已提交审核'
  )
}

const toggleTop = async (row) => {
  await siteApi.adminUpdate(row.id, { ...row, is_top: !row.is_top })
  row.is_top = !row.is_top
}

const deleteSite = async (id) => {
  await siteApi.adminDelete(id)
  ElMessage.success('删除成功')
  load()
}

const getStatusText = (s) => ({ 0: '已下架', 1: '已上架', 2: '待审核' }[s] || '')
const getStatusType = (s) => ({ 0: 'info', 1: 'success', 2: 'warning' }[s])

onMounted(load)
</script>

<style lang="scss" scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; h1 { font-size: 20px; font-weight: bold; } }
.search-bar { margin-bottom: 16px; }
</style>
