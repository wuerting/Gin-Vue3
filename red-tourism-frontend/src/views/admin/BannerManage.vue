<template>
  <div>
    <div class="page-header">
      <h1>Banner管理</h1>
      <el-button type="primary" @click="openDialog()"><el-icon><Plus /></el-icon> 新增Banner</el-button>
    </div>

    <el-card>
      <el-table :data="banners" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column label="图片" width="120">
          <template #default="{ row }">
            <el-image :src="row.image" style="width:100px;height:50px;border-radius:4px" fit="cover" />
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" min-width="140" />
        <el-table-column prop="link_type" label="链接类型" width="100" />
        <el-table-column prop="sort" label="排序" width="70" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'">{{ row.status === 1 ? '显示' : '隐藏' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160">
          <template #default="{ row }">
            <el-button link type="primary" @click="openDialog(row)">编辑</el-button>
            <el-popconfirm title="确认删除？" @confirm="deleteBanner(row.id)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="showDialog" :title="editing ? '编辑Banner' : '新增Banner'" width="500px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="标题"><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="Banner图片">
          <el-upload action="/api/v1/upload" :headers="uploadHeaders" :show-file-list="false"
            accept="image/*" :on-success="(r) => { if(r.code===200) form.image = r.data.url }">
            <div style="width:260px;height:100px;border:2px dashed #ddd;border-radius:6px;overflow:hidden;cursor:pointer;display:flex;align-items:center;justify-content:center">
              <img v-if="form.image" :src="form.image" style="width:100%;height:100%;object-fit:cover" />
              <div v-else style="color:#ccc;text-align:center"><el-icon size="28"><Plus /></el-icon><div style="font-size:12px;margin-top:4px">上传Banner图</div></div>
            </div>
          </el-upload>
        </el-form-item>
        <el-form-item label="链接类型">
          <el-select v-model="form.link_type" style="width:100%">
            <el-option label="基地" value="site" />
            <el-option label="路线" value="route" />
            <el-option label="资讯" value="article" />
            <el-option label="外部链接" value="url" />
            <el-option label="无链接" value="" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="form.link_type && form.link_type !== 'url'" label="链接目标ID">
          <el-input-number v-model="form.link_id" :min="0" style="width:100%" placeholder="填写对应ID（如基地ID=1）" />
          <div style="font-size:12px;color:#999;margin-top:4px">填写对应 基地/路线/资讯 的ID，0表示跳转列表页</div>
        </el-form-item>
        <el-form-item v-if="form.link_type === 'url'" label="外部链接">
          <el-input v-model="form.link" placeholder="https://..." />
        </el-form-item>
        <el-form-item label="排序"><el-input-number v-model="form.sort" :min="0" /></el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { adminApi } from '@/api/common'
import { useUserStore } from '@/stores/user'
const userStore = useUserStore()
const uploadHeaders = computed(() => ({ Authorization: `Bearer ${userStore.token}` }))

const loading = ref(false)
const submitting = ref(false)
const banners = ref([])
const showDialog = ref(false)
const editing = ref(null)
const form = reactive({ title: '', image: '', link_type: 'site', link: '', link_id: 0, sort: 0, status: 1 })

const load = async () => {
  loading.value = true
  try {
    const res = await adminApi.getBanners()
    banners.value = res.data || []
  } finally { loading.value = false }
}

const openDialog = (row) => {
  editing.value = row || null
  if (row) Object.assign(form, row)
  else Object.assign(form, { title: '', image: '', link_type: 'site', link: '', link_id: 0, sort: 0, status: 1 })
  showDialog.value = true
}

const handleSave = async () => {
  submitting.value = true
  try {
    if (editing.value) {
      await adminApi.updateBanner(editing.value.id, form)
      ElMessage.success('更新成功')
    } else {
      await adminApi.createBanner(form)
      ElMessage.success('创建成功')
    }
    showDialog.value = false
    load()
  } finally { submitting.value = false }
}

const deleteBanner = async (id) => {
  await adminApi.deleteBanner(id)
  ElMessage.success('删除成功')
  load()
}

onMounted(load)
</script>

<style lang="scss" scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; h1 { font-size: 20px; font-weight: bold; } }
</style>
