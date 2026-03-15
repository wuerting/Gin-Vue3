<template>
  <div class="dict-manage">
    <h1 class="page-title">系统配置 · 字典管理</h1>

    <el-tabs v-model="activeTab" type="border-card">
      <!-- ===== 区县管理 ===== -->
      <el-tab-pane label="区县管理" name="district">
        <div class="tab-header">
          <el-button type="primary" @click="openDialog('district')">
            <el-icon><Plus /></el-icon> 新增区县
          </el-button>
        </div>
        <el-table :data="districts" v-loading="loading.district" stripe>
          <el-table-column prop="id" label="ID" width="70" />
          <el-table-column prop="name" label="名称" min-width="120" />
          <el-table-column prop="code" label="代码" width="120" />
          <el-table-column prop="sort" label="排序" width="80" />
          <el-table-column prop="created_at" label="创建时间" width="160">
            <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
          </el-table-column>
          <el-table-column label="操作" width="140">
            <template #default="{ row }">
              <el-button link type="primary" @click="openDialog('district', row)">编辑</el-button>
              <el-popconfirm title="确认删除此区县？" @confirm="deleteItem('district', row.id)">
                <template #reference><el-button link type="danger">删除</el-button></template>
              </el-popconfirm>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- ===== 分类管理 ===== -->
      <el-tab-pane label="基地分类" name="category">
        <div class="tab-header">
          <el-button type="primary" @click="openDialog('category')">
            <el-icon><Plus /></el-icon> 新增分类
          </el-button>
        </div>
        <el-table :data="categories" v-loading="loading.category" stripe>
          <el-table-column prop="id" label="ID" width="70" />
          <el-table-column prop="name" label="名称" min-width="120" />
          <el-table-column label="颜色" width="100">
            <template #default="{ row }">
              <div style="display:flex;align-items:center;gap:8px">
                <div :style="{ width:'20px', height:'20px', borderRadius:'4px', background: row.color || '#ccc' }" />
                <span>{{ row.color || '-' }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="sort" label="排序" width="80" />
          <el-table-column label="操作" width="140">
            <template #default="{ row }">
              <el-button link type="primary" @click="openDialog('category', row)">编辑</el-button>
              <el-popconfirm title="确认删除此分类？" @confirm="deleteItem('category', row.id)">
                <template #reference><el-button link type="danger">删除</el-button></template>
              </el-popconfirm>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- ===== 标签管理 ===== -->
      <el-tab-pane label="基地标签" name="tag">
        <div class="tab-header">
          <el-button type="primary" @click="openDialog('tag')">
            <el-icon><Plus /></el-icon> 新增标签
          </el-button>
        </div>
        <el-table :data="tags" v-loading="loading.tag" stripe>
          <el-table-column prop="id" label="ID" width="70" />
          <el-table-column prop="name" label="名称" min-width="120">
            <template #default="{ row }">
              <el-tag :color="row.color" effect="plain">{{ row.name }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="颜色" width="100">
            <template #default="{ row }">
              <div style="display:flex;align-items:center;gap:8px">
                <div :style="{ width:'20px', height:'20px', borderRadius:'4px', background: row.color || '#ccc' }" />
                <span>{{ row.color || '-' }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="140">
            <template #default="{ row }">
              <el-button link type="primary" @click="openDialog('tag', row)">编辑</el-button>
              <el-popconfirm title="确认删除此标签？" @confirm="deleteItem('tag', row.id)">
                <template #reference><el-button link type="danger">删除</el-button></template>
              </el-popconfirm>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>

    <!-- 通用编辑弹窗 -->
    <el-dialog v-model="showDialog" :title="dialogTitle" width="420px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="请输入名称" />
        </el-form-item>
        <template v-if="currentType === 'district'">
          <el-form-item label="代码">
            <el-input v-model="form.code" placeholder="行政区划代码" />
          </el-form-item>
          <el-form-item label="经度">
            <el-input-number v-model="form.longitude" :precision="4" style="width:100%" />
          </el-form-item>
          <el-form-item label="纬度">
            <el-input-number v-model="form.latitude" :precision="4" style="width:100%" />
          </el-form-item>
          <el-form-item label="排序">
            <el-input-number v-model="form.sort" :min="0" style="width:100%" />
          </el-form-item>
        </template>
        <template v-if="currentType === 'category'">
          <el-form-item label="颜色">
            <el-color-picker v-model="form.color" />
            <el-input v-model="form.color" style="width:120px;margin-left:10px" placeholder="#ff0000" />
          </el-form-item>
          <el-form-item label="排序">
            <el-input-number v-model="form.sort" :min="0" style="width:100%" />
          </el-form-item>
        </template>
        <template v-if="currentType === 'tag'">
          <el-form-item label="颜色">
            <el-color-picker v-model="form.color" />
            <el-input v-model="form.color" style="width:120px;margin-left:10px" placeholder="#ff0000" />
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :loading="submitting">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import request from '@/api/index'

const activeTab = ref('district')
const showDialog = ref(false)
const submitting = ref(false)
const currentType = ref('district')
const editingId = ref(null)

const districts = ref([])
const categories = ref([])
const tags = ref([])
const loading = reactive({ district: false, category: false, tag: false })

const form = reactive({
  name: '', code: '', longitude: 0, latitude: 0, sort: 0, color: '', icon: '',
})

const dialogTitle = computed(() => {
  const typeMap = { district: '区县', category: '分类', tag: '标签' }
  return (editingId.value ? '编辑' : '新增') + typeMap[currentType.value]
})

const apiPath = (type, id = '') => {
  const map = { district: 'districts', category: 'categories', tag: 'tags' }
  return `/admin/${map[type]}${id ? '/' + id : ''}`
}

const loadAll = async () => {
  loading.district = true
  loading.category = true
  loading.tag = true
  try {
    const [d, c, t] = await Promise.all([
      request.get('/districts'),
      request.get('/categories'),
      request.get('/tags'),
    ])
    districts.value = d.data || []
    categories.value = c.data || []
    tags.value = t.data || []
  } finally {
    loading.district = false
    loading.category = false
    loading.tag = false
  }
}

const openDialog = (type, row = null) => {
  currentType.value = type
  editingId.value = row?.id || null
  Object.assign(form, { name: '', code: '', longitude: 0, latitude: 0, sort: 0, color: '', icon: '' })
  if (row) Object.assign(form, row)
  showDialog.value = true
}

const handleSave = async () => {
  if (!form.name.trim()) { ElMessage.warning('名称不能为空'); return }
  submitting.value = true
  try {
    const payload = { ...form }
    if (editingId.value) {
      await request.put(apiPath(currentType.value, editingId.value), payload)
      ElMessage.success('更新成功')
    } else {
      await request.post(apiPath(currentType.value), payload)
      ElMessage.success('创建成功')
    }
    showDialog.value = false
    await loadAll()
  } catch {
    ElMessage.error('操作失败')
  } finally {
    submitting.value = false
  }
}

const deleteItem = async (type, id) => {
  try {
    await request.delete(apiPath(type, id))
    ElMessage.success('删除成功')
    await loadAll()
  } catch {
    ElMessage.error('删除失败')
  }
}

const formatDate = (d) => d ? dayjs(d).format('YYYY-MM-DD HH:mm') : '-'

onMounted(loadAll)
</script>

<style lang="scss" scoped>
.page-title { font-size: 22px; font-weight: bold; margin-bottom: 20px; }
.tab-header { margin-bottom: 16px; }
</style>
