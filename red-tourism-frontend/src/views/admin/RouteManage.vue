<template>
  <div>
    <div class="page-header">
      <h1>路线管理</h1>
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon> 新增路线
      </el-button>
    </div>

    <el-card>
      <el-table :data="routes" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="name" label="路线名称" min-width="160" show-overflow-tooltip />
        <el-table-column prop="theme" label="主题" width="90" />
        <el-table-column prop="days" label="天数" width="70" />
        <el-table-column prop="view_count" label="浏览量" width="80" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ getStatusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="230" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="editRoute(row)">编辑</el-button>
            <el-button
              v-if="userStore.isAdmin && row.status === 2"
              link
              type="success"
              @click="auditRoute(row, 1)"
            >
              审核通过
            </el-button>
            <el-button
              v-if="userStore.isAdmin && row.status === 2"
              link
              type="warning"
              @click="auditRoute(row, 0)"
            >
              驳回
            </el-button>
            <el-popconfirm title="确认删除？" @confirm="deleteRoute(row.id)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination-wrap">
        <el-pagination v-model:current-page="page" :total="total" :page-size="10"
          layout="total, prev, pager, next" @current-change="load" />
      </div>
    </el-card>

    <!-- 路线表单弹窗 -->
    <el-dialog v-model="showCreateDialog" :title="editingRoute ? '编辑路线' : '新增路线'" width="600px">
      <el-form :model="form" ref="formRef" label-width="80px">
        <el-form-item label="路线名称" prop="name" :rules="[{required:true,message:'请输入名称'}]">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="主题">
          <el-select v-model="form.theme" style="width:100%">
            <el-option label="经典" value="经典" />
            <el-option label="研学" value="研学" />
            <el-option label="亲子" value="亲子" />
            <el-option label="红色" value="红色" />
          </el-select>
        </el-form-item>
        <el-form-item label="天数">
          <el-input-number v-model="form.days" :min="1" :max="7" />
        </el-form-item>
        <el-form-item label="交通方式">
          <el-input v-model="form.transport" />
        </el-form-item>
        <el-form-item label="预计里程">
          <el-input-number v-model="form.estimate_km" :min="0" />
          <span style="margin-left:8px">km</span>
        </el-form-item>
        <el-form-item label="预计时长">
          <el-input-number v-model="form.estimate_hour" :min="0" />
          <span style="margin-left:8px">小时</span>
        </el-form-item>
        <el-form-item label="封面图片">
          <el-upload action="/api/v1/upload" :headers="uploadHeaders" :show-file-list="false"
            accept="image/*" :on-success="(r) => { if(r.code===200) form.cover = r.data.url }">
            <div style="width:200px;height:110px;border:2px dashed #ddd;border-radius:6px;overflow:hidden;cursor:pointer;display:flex;align-items:center;justify-content:center">
              <img v-if="form.cover" :src="form.cover" style="width:100%;height:100%;object-fit:cover" />
              <div v-else style="color:#ccc;text-align:center"><el-icon size="28"><Plus /></el-icon><div style="font-size:12px;margin-top:4px">上传封面</div></div>
            </div>
          </el-upload>
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { routeApi } from '@/api/common'
import { useUserStore } from '@/stores/user'
const userStore = useUserStore()
const uploadHeaders = computed(() => ({ Authorization: `Bearer ${userStore.token}` }))

const loading = ref(false)
const submitting = ref(false)
const routes = ref([])
const total = ref(0)
const page = ref(1)
const showCreateDialog = ref(false)
const editingRoute = ref(null)
const formRef = ref()

const form = reactive({ name: '', theme: '经典', days: 1, transport: '', estimate_km: 0, estimate_hour: 0, cover: '', description: '' })

const load = async () => {
  loading.value = true
  try {
    const res = await routeApi.adminGetList({ page: page.value })
    routes.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally { loading.value = false }
}

const editRoute = (row) => {
  editingRoute.value = row
  Object.assign(form, row)
  showCreateDialog.value = true
}

const handleSave = async () => {
  await formRef.value.validate()
  submitting.value = true
  try {
    if (editingRoute.value) {
      await routeApi.adminUpdate(editingRoute.value.id, form)
      ElMessage.success('更新成功')
    } else {
      await routeApi.adminCreate(form)
      ElMessage.success('创建成功')
    }
    showCreateDialog.value = false
    editingRoute.value = null
    load()
  } finally { submitting.value = false }
}

const deleteRoute = async (id) => {
  await routeApi.adminDelete(id)
  ElMessage.success('删除成功')
  load()
}

const auditRoute = async (row, status) => {
  await routeApi.adminUpdate(row.id, { ...row, status })
  row.status = status
  ElMessage.success(status === 1 ? '已审核通过并上架' : '已驳回')
}

const getStatusText = (s) => ({ 0: '下架', 1: '上架', 2: '待审核' }[s] || '未知')
const getStatusType = (s) => ({ 0: 'info', 1: 'success', 2: 'warning' }[s] || 'info')

onMounted(load)
</script>

<style lang="scss" scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; h1 { font-size: 20px; font-weight: bold; } }
</style>
