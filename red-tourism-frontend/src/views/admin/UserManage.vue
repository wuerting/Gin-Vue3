<template>
  <div>
    <div class="page-header">
      <h1>用户管理</h1>
      <el-button type="primary" @click="openCreateDialog">
        <el-icon><Plus /></el-icon> 新增用户
      </el-button>
    </div>

    <!-- 搜索栏 -->
    <el-card style="margin-bottom:16px">
      <el-row :gutter="16" align="middle">
        <el-col :span="8">
          <el-input
            v-model="search.keyword"
            placeholder="搜索用户名/昵称/邮箱"
            clearable
            @clear="doSearch"
            @keyup.enter="doSearch"
          >
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
        </el-col>
        <el-col :span="6">
          <el-select v-model="search.role" placeholder="按角色筛选" clearable @change="doSearch" style="width:100%">
            <el-option label="普通用户" value="user" />
            <el-option label="运营员" value="operator" />
            <el-option label="管理员" value="admin" />
          </el-select>
        </el-col>
        <el-col :span="4">
          <el-button type="primary" @click="doSearch">
            <el-icon><Search /></el-icon> 搜索
          </el-button>
        </el-col>
        <el-col :span="6" style="text-align:right">
          <el-tag type="info">共 {{ total }} 名用户</el-tag>
        </el-col>
      </el-row>
    </el-card>

    <el-card>
      <el-table :data="users" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column label="头像" width="60">
          <template #default="{ row }">
            <el-avatar :src="row.avatar" :size="32">{{ row.nickname?.[0] }}</el-avatar>
          </template>
        </el-table-column>
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="nickname" label="昵称" width="120" />
        <el-table-column prop="email" label="邮箱" min-width="160" show-overflow-tooltip />
        <el-table-column prop="phone" label="手机" width="130" />
        <el-table-column label="角色" width="90">
          <template #default="{ row }">
            <el-tag :type="getRoleType(row.role)" size="small">{{ getRoleLabel(row.role) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ row.status === 1 ? '正常' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="last_login" label="最后登录" width="155">
          <template #default="{ row }">{{ row.last_login ? formatDate(row.last_login) : '从未' }}</template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEditDialog(row)">编辑</el-button>
            <el-select
              v-model="row.role"
              size="small"
              style="width:90px"
              @change="updateRole(row)"
            >
              <el-option label="普通用户" value="user" />
              <el-option label="运营员" value="operator" />
              <el-option label="管理员" value="admin" />
            </el-select>
            <el-button
              link
              :type="row.status === 1 ? 'danger' : 'success'"
              @click="toggleStatus(row)"
              style="margin-left:8px"
            >
              {{ row.status === 1 ? '禁用' : '启用' }}
            </el-button>
            <el-popconfirm title="确认删除该用户？" @confirm="deleteUser(row)">
              <template #reference>
                <el-button link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div style="margin-top:16px;display:flex;justify-content:flex-end">
        <el-pagination
          v-model:current-page="page"
          :total="total"
          :page-size="pageSize"
          :page-sizes="[20, 50, 100]"
          layout="total, sizes, prev, pager, next"
          @current-change="load"
          @size-change="(s) => { pageSize = s; load() }"
        />
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑用户' : '新增用户'" width="520px">
      <el-form :model="form" ref="formRef" label-width="90px">
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="form.nickname" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="form.phone" />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="form.role" style="width:100%">
            <el-option label="普通用户" value="user" />
            <el-option label="运营员" value="operator" />
            <el-option label="管理员" value="admin" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :label="1">正常</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="isEdit ? '重置密码' : '密码'" required>
          <el-input v-model="form.password" type="password" show-password :placeholder="isEdit ? '留空则不修改密码' : '至少6位'" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveUser">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { adminApi } from '@/api/common'

const loading = ref(false)
const users = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const search = reactive({ keyword: '', role: '' })
const dialogVisible = ref(false)
const isEdit = ref(false)
const saving = ref(false)
const editingUserId = ref(null)
const formRef = ref()
const form = reactive({
  username: '',
  nickname: '',
  email: '',
  phone: '',
  role: 'user',
  status: 1,
  password: '',
})

const load = async () => {
  loading.value = true
  try {
    const res = await adminApi.getUsers({
      page: page.value,
      page_size: pageSize.value,
      keyword: search.keyword,
      role: search.role,
    })
    users.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally { loading.value = false }
}

const doSearch = () => { page.value = 1; load() }

const resetForm = () => {
  Object.assign(form, {
    username: '',
    nickname: '',
    email: '',
    phone: '',
    role: 'user',
    status: 1,
    password: '',
  })
}

const openCreateDialog = () => {
  isEdit.value = false
  editingUserId.value = null
  resetForm()
  dialogVisible.value = true
}

const openEditDialog = (row) => {
  isEdit.value = true
  editingUserId.value = row.id
  resetForm()
  Object.assign(form, {
    username: row.username || '',
    nickname: row.nickname || '',
    email: row.email || '',
    phone: row.phone || '',
    role: row.role || 'user',
    status: row.status ?? 1,
    password: '',
  })
  dialogVisible.value = true
}

const saveUser = async () => {
  if (!form.username) {
    ElMessage.warning('用户名不能为空')
    return
  }
  if (!isEdit.value && (!form.password || form.password.length < 6)) {
    ElMessage.warning('新用户密码至少6位')
    return
  }
  saving.value = true
  try {
    const payload = {
      username: form.username,
      nickname: form.nickname,
      email: form.email,
      phone: form.phone,
      role: form.role,
      status: form.status,
    }
    if (form.password) payload.password = form.password

    if (isEdit.value) {
      await adminApi.updateUser(editingUserId.value, payload)
      ElMessage.success('用户更新成功')
    } else {
      await adminApi.createUser(payload)
      ElMessage.success('用户创建成功')
    }
    dialogVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error(e?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

const updateRole = async (row) => {
  try {
    await adminApi.updateUser(row.id, { role: row.role })
    ElMessage.success('角色已更新为：' + getRoleLabel(row.role))
  } catch { ElMessage.error('更新失败') }
}

const toggleStatus = async (row) => {
  const newStatus = row.status === 1 ? 0 : 1
  try {
    await adminApi.updateUser(row.id, { status: newStatus })
    row.status = newStatus
    ElMessage.success(newStatus === 1 ? '已启用该用户' : '已禁用该用户')
  } catch { ElMessage.error('操作失败') }
}

const deleteUser = async (row) => {
  try {
    await adminApi.deleteUser(row.id)
    ElMessage.success('删除成功')
    await load()
  } catch (e) {
    ElMessage.error(e?.message || '删除失败')
  }
}

const getRoleLabel = (r) => ({ user: '普通用户', operator: '运营员', admin: '管理员' }[r] || r)
const getRoleType = (r) => ({ user: '', operator: 'warning', admin: 'danger' }[r])
const formatDate = (d) => dayjs(d).format('YYYY-MM-DD HH:mm')

onMounted(load)
</script>

<style lang="scss" scoped>
.page-header { margin-bottom: 20px; h1 { font-size: 20px; font-weight: bold; } }
</style>
