<template>
  <div>
    <div class="page-header">
      <h1>活动管理</h1>
      <el-button type="primary" @click="openDialog()"><el-icon><Plus /></el-icon> 新增活动</el-button>
    </div>

    <el-card>
      <el-table :data="activities" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column label="封面" width="80">
          <template #default="{ row }">
            <el-image v-if="row.cover" :src="row.cover" style="width:60px;height:40px;border-radius:4px" fit="cover" />
            <span v-else style="color:#ccc;font-size:12px">无图</span>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="活动标题" min-width="160" show-overflow-tooltip />
        <el-table-column label="地点" width="120">
          <template #default="{ row }">{{ row.site?.name || '未关联' }}</template>
        </el-table-column>
        <el-table-column label="开始时间" width="155">
          <template #default="{ row }">{{ formatDate(row.start_at) }}</template>
        </el-table-column>
        <el-table-column label="结束时间" width="155">
          <template #default="{ row }">{{ formatDate(row.end_at) }}</template>
        </el-table-column>
        <el-table-column label="报名" width="90">
          <template #default="{ row }">{{ row.reg_count }}/{{ row.max_count || '∞' }}</template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ getStatusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="300" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openDialog(row)">编辑</el-button>
            <el-button
              v-if="userStore.isAdmin && row.status === 4"
              link
              type="success"
              @click="auditActivity(row, 1)"
            >
              审核通过
            </el-button>
            <el-button
              v-if="userStore.isAdmin && row.status === 4"
              link
              type="warning"
              @click="auditActivity(row, 0)"
            >
              驳回
            </el-button>
            <el-button link type="success" @click="viewRegistrations(row)">报名名单</el-button>
            <el-popconfirm title="确认删除该活动？" @confirm="handleDelete(row.id)">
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

    <!-- 活动表单 -->
    <el-dialog v-model="showDialog" :title="editing ? '编辑活动' : '新增活动'" width="640px" destroy-on-close>
      <el-form :model="form" :rules="rules" ref="formRef" label-width="90px">
        <el-form-item label="活动标题" prop="title">
          <el-input v-model="form.title" placeholder="请输入活动标题" />
        </el-form-item>
        <el-form-item label="关联基地">
          <el-select v-model="form.site_id" clearable placeholder="选择关联基地（可选）" style="width:100%">
            <el-option v-for="s in siteList" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="开始时间" prop="start_at">
          <el-date-picker v-model="form.start_at" type="datetime" placeholder="选择开始时间"
            format="YYYY-MM-DD HH:mm" value-format="YYYY-MM-DDTHH:mm:ss+08:00" style="width:100%" />
        </el-form-item>
        <el-form-item label="结束时间" prop="end_at">
          <el-date-picker v-model="form.end_at" type="datetime" placeholder="选择结束时间"
            format="YYYY-MM-DD HH:mm" value-format="YYYY-MM-DDTHH:mm:ss+08:00" style="width:100%" />
        </el-form-item>
        <el-form-item label="最大名额">
          <el-input-number v-model="form.max_count" :min="0" />
          <span style="margin-left:8px;color:#999;font-size:12px">0 = 不限名额</span>
        </el-form-item>
        <el-form-item label="允许报名">
          <el-switch v-model="form.is_booking" active-text="开启" inactive-text="关闭" />
        </el-form-item>
        <el-form-item label="封面图片">
          <div class="upload-wrap">
            <el-upload action="/api/v1/upload" :headers="uploadHeaders" :show-file-list="false"
              accept="image/*" :on-success="onCoverSuccess" :before-upload="beforeUpload">
              <div class="upload-preview" v-if="form.cover">
                <img :src="form.cover" style="width:200px;height:120px;object-fit:cover;border-radius:6px" />
                <div class="upload-mask"><el-icon size="24" color="#fff"><Upload /></el-icon></div>
              </div>
              <div class="upload-placeholder" v-else>
                <el-icon size="28" color="#ccc"><Plus /></el-icon>
                <span>上传封面</span>
              </div>
            </el-upload>
          </div>
        </el-form-item>
        <el-form-item label="活动描述">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="活动简介" />
        </el-form-item>
        <el-form-item label="注意事项">
          <el-input v-model="form.notice" type="textarea" :rows="2" placeholder="参与须知" />
        </el-form-item>
        <el-form-item label="活动状态">
          <el-select v-model="form.status" style="width:100%">
            <el-option label="报名中" :value="1" />
            <el-option label="进行中" :value="2" />
            <el-option label="已结束" :value="3" />
            <el-option label="待审核" :value="4" />
            <el-option label="下架" :value="0" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- 报名名单弹窗 -->
    <el-dialog v-model="showRegDialog" title="报名名单" width="700px">
      <el-table :data="registrations" stripe>
        <el-table-column prop="user.nickname" label="用户" width="100" />
        <el-table-column prop="name" label="报名人" width="100" />
        <el-table-column prop="phone" label="手机号" width="130" />
        <el-table-column prop="count" label="人数" width="70" />
        <el-table-column prop="note" label="备注" min-width="120" show-overflow-tooltip />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : row.status === 2 ? '' : 'danger'">
              {{ { 1: '已报名', 2: '已签到', 0: '已取消' }[row.status] }}
            </el-tag>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { activityApi } from '@/api/common'
import { siteApi } from '@/api/site'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const loading = ref(false)
const submitting = ref(false)
const activities = ref([])
const total = ref(0)
const page = ref(1)
const showDialog = ref(false)
const showRegDialog = ref(false)
const editing = ref(null)
const registrations = ref([])
const formRef = ref()
const siteList = ref([])

const uploadHeaders = computed(() => ({
  Authorization: `Bearer ${userStore.token}`,
}))

const defaultForm = () => ({
  title: '', site_id: null, start_at: '', end_at: '',
  max_count: 0, is_booking: true, cover: '',
  description: '', notice: '', status: 1,
})
const form = reactive(defaultForm())

const rules = {
  title: [{ required: true, message: '请输入活动标题', trigger: 'blur' }],
  start_at: [{ required: true, message: '请选择开始时间', trigger: 'change' }],
  end_at: [{ required: true, message: '请选择结束时间', trigger: 'change' }],
}

const load = async () => {
  loading.value = true
  try {
    const res = await activityApi.adminGetList({ page: page.value })
    activities.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally { loading.value = false }
}

const loadSites = async () => {
  const res = await siteApi.getList({ page_size: 100 })
  siteList.value = res.data?.list || []
}

const openDialog = (row) => {
  editing.value = row || null
  Object.assign(form, defaultForm())
  if (row) {
    Object.assign(form, {
      title: row.title,
      site_id: row.site_id || null,
      start_at: row.start_at || '',
      end_at: row.end_at || '',
      max_count: row.max_count || 0,
      is_booking: row.is_booking ?? true,
      cover: row.cover || '',
      description: row.description || '',
      notice: row.notice || '',
      status: row.status ?? 1,
    })
  }
  showDialog.value = true
}

const handleSave = async () => {
  await formRef.value.validate()
  submitting.value = true
  try {
    const payload = { ...form }
    if (!payload.site_id) payload.site_id = 0
    if (editing.value) {
      await activityApi.adminUpdate(editing.value.id, payload)
      ElMessage.success('更新成功')
    } else {
      await activityApi.adminCreate(payload)
      ElMessage.success('创建成功')
    }
    showDialog.value = false
    load()
  } catch (e) {
    // 错误已由拦截器处理
  } finally { submitting.value = false }
}

const handleDelete = async (id) => {
  await activityApi.adminDelete(id)
  ElMessage.success('删除成功')
  load()
}

const auditActivity = async (row, status) => {
  await activityApi.adminUpdate(row.id, { ...row, status })
  row.status = status
  ElMessage.success(status === 1 ? '已审核通过并发布' : '已驳回')
}

const viewRegistrations = async (row) => {
  const res = await activityApi.adminGetRegistrations(row.id)
  registrations.value = res.data?.list || []
  showRegDialog.value = true
}

const onCoverSuccess = (res) => {
  if (res.code === 200) {
    form.cover = res.data.url
    ElMessage.success('图片上传成功')
  }
}

const beforeUpload = (file) => {
  const isImage = file.type.startsWith('image/')
  const isLt10M = file.size / 1024 / 1024 < 10
  if (!isImage) { ElMessage.error('只能上传图片文件'); return false }
  if (!isLt10M) { ElMessage.error('图片不能超过10MB'); return false }
  return true
}

const getStatusText = (s) => ({ 1: '报名中', 2: '进行中', 3: '已结束', 4: '待审核', 0: '已下架' }[s] || '')
const getStatusType = (s) => ({ 1: 'success', 2: '', 3: 'info', 4: 'warning', 0: 'danger' }[s])
const formatDate = (d) => d ? dayjs(d).format('YYYY-MM-DD HH:mm') : '--'

onMounted(() => { load(); loadSites() })
</script>

<style lang="scss" scoped>
.page-header {
  display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;
  h1 { font-size: 20px; font-weight: bold; }
}
.upload-wrap {
  .el-upload { display: block; }
  .upload-placeholder {
    width: 200px; height: 120px; border: 2px dashed #ddd; border-radius: 6px;
    display: flex; flex-direction: column; align-items: center; justify-content: center;
    cursor: pointer; color: #999; font-size: 13px; gap: 8px;
    &:hover { border-color: var(--primary, #c0392b); }
  }
  .upload-preview {
    position: relative; display: inline-block;
    &:hover .upload-mask { opacity: 1; }
    .upload-mask {
      position: absolute; inset: 0; background: rgba(0,0,0,.4); opacity: 0;
      transition: opacity .2s; border-radius: 6px;
      display: flex; align-items: center; justify-content: center; cursor: pointer;
    }
  }
}
</style>
