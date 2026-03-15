<template>
  <div>
    <div class="page-header">
      <h1>{{ isEdit ? '编辑基地' : '新增基地' }}</h1>
    </div>

    <el-form :model="form" :rules="rules" ref="formRef" label-width="100px" v-loading="loading">
      <el-row :gutter="24">
        <el-col :span="16">
          <el-card title="基础信息" class="form-card">
            <template #header><span>基础信息</span></template>
            <el-form-item label="基地名称" prop="name">
              <el-input v-model="form.name" placeholder="请输入基地名称" />
            </el-form-item>
            <el-form-item label="副标题">
              <el-input v-model="form.subtitle" placeholder="简短描述" />
            </el-form-item>
            <el-form-item label="所属区县" prop="district_id">
              <el-select v-model="form.district_id" style="width:100%">
                <el-option v-for="d in districts" :key="d.id" :label="d.name" :value="d.id" />
              </el-select>
            </el-form-item>
            <el-form-item label="分类" prop="category_id">
              <el-select v-model="form.category_id" style="width:100%">
                <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
              </el-select>
            </el-form-item>
            <el-form-item label="详细地址" prop="address">
              <el-input v-model="form.address" />
            </el-form-item>
            <el-row :gutter="12">
              <el-col :span="12">
                <el-form-item label="经度" prop="longitude">
                  <el-input v-model.number="form.longitude" placeholder="例：106.9274" />
                </el-form-item>
              </el-col>
              <el-col :span="12">
                <el-form-item label="纬度" prop="latitude">
                  <el-input v-model.number="form.latitude" placeholder="例：27.7254" />
                </el-form-item>
              </el-col>
            </el-row>
            <el-form-item label="联系电话">
              <el-input v-model="form.phone" />
            </el-form-item>
            <el-form-item label="开放时间">
              <el-input v-model="form.open_time" placeholder="例：08:30-17:30（周一闭馆）" />
            </el-form-item>
            <el-form-item label="票务说明">
              <el-input v-model="form.ticket_info" />
            </el-form-item>
            <el-form-item label="需要预约">
              <el-switch v-model="form.is_booking" />
            </el-form-item>
            <el-form-item label="首页推荐">
              <el-switch v-model="form.is_top" />
            </el-form-item>
            <el-form-item label="状态">
              <el-radio-group v-model="form.status">
                <el-radio :label="1">上架</el-radio>
                <el-radio :label="0">下架</el-radio>
              </el-radio-group>
            </el-form-item>
          </el-card>

          <el-card class="form-card">
            <template #header><span>简介内容</span></template>
            <el-form-item label="基地简介" prop="description">
              <el-input v-model="form.description" type="textarea" :rows="4" placeholder="基地概况描述" />
            </el-form-item>
            <el-form-item label="历史背景">
              <el-input v-model="form.history" type="textarea" :rows="6" placeholder="历史故事、背景介绍（支持HTML）" />
            </el-form-item>
            <el-form-item label="交通指南">
              <el-input v-model="form.transport" type="textarea" :rows="3" placeholder="公交、自驾、停车等" />
            </el-form-item>
          </el-card>

          <el-card class="form-card">
            <template #header><span>多媒体资源</span></template>
            <el-form-item label="360°全景图">
              <el-input v-model="form.panorama_url" placeholder="填入等距圆柱投影全景图的完整URL" clearable>
                <template #prefix><el-icon><View /></el-icon></template>
              </el-input>
              <div class="field-hint">支持任意公开访问的等距全景图片URL</div>
            </el-form-item>
            <el-form-item label="宣传视频">
              <div class="video-upload-area" v-if="!form.video_url">
                <el-upload
                  :action="uploadUrl"
                  :headers="uploadHeaders"
                  :show-file-list="false"
                  accept="video/mp4,video/webm"
                  :on-success="handleVideoSuccess"
                  :on-error="() => ElMessage.error('视频上传失败')"
                  :before-upload="beforeVideoUpload"
                >
                  <el-button :icon="VideoPlay">上传视频文件</el-button>
                </el-upload>
                <span class="field-hint">支持 mp4/webm 格式，最大 800MB</span>
              </div>
              <div v-else class="video-preview">
                <video :src="form.video_url" style="max-width:100%;max-height:120px;" controls />
                <el-button size="small" type="danger" @click="form.video_url=''" style="margin-top:6px">
                  移除视频
                </el-button>
              </div>
            </el-form-item>
          </el-card>
        </el-col>

        <el-col :span="8">
          <el-card class="form-card">
            <template #header><span>封面图片</span></template>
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
          </el-card>

          <el-card class="form-card">
            <template #header><span>标签</span></template>
            <el-checkbox-group v-model="form.tag_ids">
              <el-checkbox v-for="tag in tags" :key="tag.id" :label="tag.id">{{ tag.name }}</el-checkbox>
            </el-checkbox-group>
          </el-card>
        </el-col>
      </el-row>

      <div class="form-actions">
        <el-button @click="$router.back()">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">
          {{ isEdit ? '保存修改' : '立即创建' }}
        </el-button>
      </div>
    </el-form>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { VideoPlay } from '@element-plus/icons-vue'
import { siteApi } from '@/api/site'
import { commonApi } from '@/api/common'

const route = useRoute()
const router = useRouter()
const formRef = ref()
const loading = ref(false)
const submitting = ref(false)
const districts = ref([])
const categories = ref([])
const tags = ref([])

const isEdit = computed(() => !!route.params.id)
const uploadUrl = '/api/v1/upload'
const uploadHeaders = { Authorization: `Bearer ${localStorage.getItem('token')}` }

const form = reactive({
  name: '', subtitle: '', description: '', history: '', transport: '',
  cover: '', district_id: '', category_id: '', address: '',
  longitude: 0, latitude: 0, phone: '', open_time: '', ticket_info: '',
  is_booking: false, is_top: false, status: 1, tag_ids: [],
  panorama_url: '', video_url: '',
})

const rules = {
  name: [{ required: true, message: '请输入基地名称' }],
  district_id: [{ required: true, message: '请选择区县' }],
  category_id: [{ required: true, message: '请选择分类' }],
  address: [{ required: true, message: '请输入地址' }],
  description: [{ required: true, message: '请输入基地简介' }],
  longitude: [
    { required: true, message: '请输入经度', trigger: 'blur' },
    { type: 'number', message: '经度必须是数字', trigger: 'blur' },
  ],
  latitude: [
    { required: true, message: '请输入纬度', trigger: 'blur' },
    { type: 'number', message: '纬度必须是数字', trigger: 'blur' },
  ],
}

onMounted(async () => {
  const [d, c, t] = await Promise.all([commonApi.getDistricts(), commonApi.getCategories(), commonApi.getTags()])
  districts.value = d.data || []
  categories.value = c.data || []
  tags.value = t.data || []

  if (isEdit.value) {
    loading.value = true
    try {
      const res = await siteApi.getDetail(route.params.id)
      const site = res.data.site
      Object.assign(form, site)
      form.tag_ids = site.tags?.map(t => t.id) || []
      form.district_id = site.district_id
      form.category_id = site.category_id
    } finally { loading.value = false }
  }
})

const handleCoverSuccess = (res) => {
  form.cover = res.data?.url || ''
}

const handleVideoSuccess = (res) => {
  form.video_url = res.data?.url || ''
  ElMessage.success('视频上传成功')
}

const beforeVideoUpload = (file) => {
  const isVideo = ['video/mp4', 'video/webm'].includes(file.type)
  const isLt800M = file.size / 1024 / 1024 < 800
  if (!isVideo) { ElMessage.error('只支持 mp4/webm 格式'); return false }
  if (!isLt800M) { ElMessage.error('视频大小不能超过 800MB'); return false }
  return true
}

const handleSubmit = async () => {
  await formRef.value.validate()
  if (!form.longitude || !form.latitude) {
    ElMessage.warning('请填写有效经纬度，否则地图不会显示该基地')
    return
  }
  if (form.longitude < 73 || form.longitude > 136 || form.latitude < 3 || form.latitude > 54) {
    ElMessage.warning('经纬度范围不正确，请检查后再保存')
    return
  }
  submitting.value = true
  try {
    const data = { ...form }
    if (isEdit.value) {
      await siteApi.adminUpdate(route.params.id, data)
      ElMessage.success('修改成功')
    } else {
      await siteApi.adminCreate(data)
      ElMessage.success('创建成功')
    }
    router.push('/admin/sites')
  } finally { submitting.value = false }
}
</script>

<style lang="scss" scoped>
.page-header { margin-bottom: 20px; h1 { font-size: 20px; font-weight: bold; } }
.form-card { margin-bottom: 16px; }
.form-actions { text-align: center; padding: 24px 0; }
.cover-upload { width: 100%; }
.upload-area { height: 160px; border: 2px dashed #e0e0e0; border-radius: 8px; display: flex; flex-direction: column; align-items: center; justify-content: center; cursor: pointer; color: #999; &:hover { border-color: var(--primary); color: var(--primary); } }
.cover-preview { width: 100%; height: 160px; object-fit: cover; border-radius: 8px; }
.field-hint { font-size: 12px; color: #999; margin-top: 4px; }
.video-upload-area { display: flex; align-items: center; gap: 12px; }
.video-preview { display: flex; flex-direction: column; }
</style>
