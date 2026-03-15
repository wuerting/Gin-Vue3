<template>
  <div>
    <div class="page-header">
      <h1>操作日志</h1>
    </div>

    <!-- 搜索栏 -->
    <el-card style="margin-bottom:16px">
      <el-row :gutter="16">
        <el-col :span="8">
          <el-input v-model="search.username" placeholder="按操作人搜索" clearable @clear="loadLogs" @keyup.enter="loadLogs">
            <template #prefix><el-icon><User /></el-icon></template>
          </el-input>
        </el-col>
        <el-col :span="8">
          <el-input v-model="search.module" placeholder="按模块搜索（如 sites）" clearable @clear="loadLogs" @keyup.enter="loadLogs">
            <template #prefix><el-icon><Grid /></el-icon></template>
          </el-input>
        </el-col>
        <el-col :span="4">
          <el-button type="primary" @click="loadLogs">
            <el-icon><Search /></el-icon> 查询
          </el-button>
        </el-col>
        <el-col :span="4" style="text-align:right">
          <el-tag type="info">共 {{ total }} 条记录</el-tag>
        </el-col>
      </el-row>
    </el-card>

    <el-card>
      <el-table :data="logs" v-loading="loading" stripe size="small">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="username" label="操作人" width="120" />
        <el-table-column prop="method" label="方法" width="80">
          <template #default="{ row }">
            <el-tag
              :type="methodType(row.method)"
              size="small"
              effect="plain"
            >{{ row.method }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="path" label="接口路径" min-width="200" show-overflow-tooltip />
        <el-table-column prop="module" label="模块" width="100" />
        <el-table-column prop="status_code" label="状态码" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status_code < 400 ? 'success' : 'danger'" size="small">
              {{ row.status_code }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="latency" label="耗时(ms)" width="100" />
        <el-table-column prop="ip" label="IP" width="130" />
        <el-table-column prop="created_at" label="时间" width="160">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
      </el-table>

      <div style="margin-top:16px;display:flex;justify-content:flex-end">
        <el-pagination
          v-model:current-page="page"
          :total="total"
          :page-size="pageSize"
          :page-sizes="[20, 50, 100]"
          layout="total, sizes, prev, pager, next"
          @current-change="loadLogs"
          @size-change="(s) => { pageSize = s; loadLogs() }"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import dayjs from 'dayjs'
import request from '@/api/index'

const logs = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const search = reactive({ username: '', module: '' })

const loadLogs = async () => {
  loading.value = true
  try {
    const res = await request.get('/admin/logs', {
      params: {
        page: page.value,
        page_size: pageSize.value,
        username: search.username,
        module: search.module,
      },
    })
    logs.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally {
    loading.value = false
  }
}

const methodType = (m) => ({
  GET: 'info', POST: 'success', PUT: 'warning', DELETE: 'danger', PATCH: ''
}[m] || '')

const formatDate = (d) => d ? dayjs(d).format('YYYY-MM-DD HH:mm:ss') : '-'

onMounted(loadLogs)
</script>

<style lang="scss" scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; h1 { font-size: 20px; font-weight: bold; } }
</style>
