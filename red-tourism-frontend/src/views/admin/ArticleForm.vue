<template>
  <div>
    <div class="page-header">
      <h1>{{ isEdit ? '编辑资讯' : '发布资讯' }}</h1>
    </div>

    <el-form :model="form" :rules="rules" ref="formRef" label-width="80px" v-loading="loading">
      <el-row :gutter="24">
        <el-col :span="17">
          <el-card class="form-card">
            <el-form-item label="标题" prop="title">
              <el-input v-model="form.title" placeholder="资讯标题" />
            </el-form-item>
            <el-form-item label="摘要">
              <el-input v-model="form.summary" type="textarea" :rows="2" placeholder="简短摘要（可选）" />
            </el-form-item>
            <el-form-item label="正文" prop="content">
              <div style="border: 1px solid #e4e7ed; border-radius: 4px; margin-bottom: 16px;">
                <Toolbar
                  :editor="editorRef"
                  :defaultConfig="toolbarConfig"
                  :mode="'default'"
                  style="border-bottom: 1px solid #e4e7ed"
                />
                <Editor
                  v-model="form.content"
                  :defaultConfig="editorConfig"
                  mode="default"
                  style="height: 500px; overflow-y: auto"
                  @onCreated="handleCreated"
                />
              </div>
            </el-form-item>
          </el-card>
        </el-col>

        <el-col :span="7">
          <el-card class="form-card">
            <template #header><span>发布设置</span></template>
            <el-form-item label="分类" prop="category">
              <el-select v-model="form.category" style="width:100%">
                <el-option label="公告通知" value="notice" />
                <el-option label="最新新闻" value="news" />
                <el-option label="旅游攻略" value="guide" />
                <el-option label="基地动态" value="dynamic" />
              </el-select>
            </el-form-item>
            <el-form-item label="封面">
              <el-upload
                class="cover-upload"
                :action="uploadUrl"
                :headers="uploadHeaders"
                :show-file-list="false"
                accept="image/*"
                :on-success="handleCoverSuccess"
              >
                <div class="upload-area" v-if="!form.cover">
                  <el-icon size="40" color="#ccc"><Plus /></el-icon>
                  <p>点击上传封面图</p>
                </div>
                <img v-else :src="form.cover" class="cover-preview" />
              </el-upload>
            </el-form-item>
            <el-form-item label="状态">
              <el-radio-group v-model="form.status">
                <el-radio :label="1">发布</el-radio>
                <el-radio :label="0">草稿</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="置顶">
              <el-switch v-model="form.is_top" />
            </el-form-item>
          </el-card>
        </el-col>
      </el-row>

      <div class="form-actions">
        <el-button @click="$router.back()">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">
          {{ isEdit ? '保存' : '发布' }}
        </el-button>
      </div>
    </el-form>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { articleApi } from '@/api/common'
import { Editor, Toolbar } from '@wangeditor/editor-for-vue'
import '@wangeditor/editor/dist/css/style.css'

const route = useRoute()
const router = useRouter()
const formRef = ref()
const loading = ref(false)
const submitting = ref(false)
const isEdit = computed(() => !!route.params.id)
const editorRef = ref(null)

const uploadUrl = '/api/v1/upload'
const uploadHeaders = { Authorization: `Bearer ${localStorage.getItem('token')}` }

const form = reactive({ title: '', summary: '', content: '', cover: '', category: 'news', status: 1, is_top: false })
const rules = {
  title: [{ required: true, message: '请输入标题' }],
  content: [{ required: true, message: '请输入正文' }],
  category: [{ required: true, message: '请选择分类' }],
}

const toolbarConfig = {
  toolbarKeys: [
    'bold', 'italic', 'underline', 'through',
    'fontSize', 'fontFamily', 'textColor', 'bgColor',
    'alignLeft', 'alignCenter', 'alignRight',
    'lineHeight',
    'list-ul', 'list-ol', 'todo',
    'indent', 'outdent',
    'link', 'image', 'video',
    'divider',
    'code', 'codeBlock',
    'blockquote',
    'heading', 'todo',
    'table',
    'emoji',
    'undo', 'redo'
  ]
}

const editorConfig = {
  placeholder: '请输入资讯正文...',
  MENU_CONF: {
    uploadImage: {
      server: '/api/v1/upload',
      fieldName: 'file',
      maxFileSize: 5 * 1024 * 1024,
      maxNumberOfFiles: 10,
      allowedFileTypes: ['image/*']
    }
  }
}

const handleCreated = (editor) => {
  editorRef.value = editor
}

const handleCoverSuccess = (res) => {
  form.cover = res.data?.url || ''
}

onMounted(async () => {
  if (isEdit.value) {
    loading.value = true
    const res = await articleApi.getDetail(route.params.id)
    Object.assign(form, res.data.article)
    await nextTick()
    loading.value = false
  }
})

const handleSubmit = async () => {
  await formRef.value.validate()
  submitting.value = true
  try {
    if (isEdit.value) {
      await articleApi.adminUpdate(route.params.id, form)
      ElMessage.success('保存成功')
    } else {
      await articleApi.adminCreate(form)
      ElMessage.success('发布成功')
    }
    router.push('/admin/articles')
  } finally { submitting.value = false }
}
</script>

<style lang="scss" scoped>
.page-header { margin-bottom: 20px; h1 { font-size: 20px; font-weight: bold; } }
.form-card { margin-bottom: 16px; }
.form-actions { text-align: center; padding: 16px 0; }
.cover-upload { width: 100%; }
.upload-area { height: 160px; border: 2px dashed #e0e0e0; border-radius: 8px; display: flex; flex-direction: column; align-items: center; justify-content: center; cursor: pointer; color: #999; &:hover { border-color: var(--primary); color: var(--primary); } }
.cover-preview { width: 100%; height: 160px; object-fit: cover; border-radius: 8px; }
</style>
