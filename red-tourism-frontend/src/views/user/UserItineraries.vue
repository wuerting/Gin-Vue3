<template>
  <div>
    <div class="section-header">
      <h2 class="section-title">我的行程</h2>
      <el-button type="primary" @click="showCreate = true">
        <el-icon><Plus /></el-icon> 新建行程
      </el-button>
    </div>

    <div v-loading="loading">
      <div class="itinerary-list">
        <div v-for="it in itineraries" :key="it.id" class="itinerary-card">
          <div class="it-header">
            <h3>{{ it.name }}</h3>
            <div class="it-actions">
              <el-tag size="small">{{ it.days }}天</el-tag>
              <el-tag size="small" v-if="it.is_public" type="success">公开</el-tag>
              <el-popconfirm title="确认删除行程？" @confirm="deleteItinerary(it.id)">
                <template #reference>
                  <el-button link type="danger" size="small">删除</el-button>
                </template>
              </el-popconfirm>
            </div>
          </div>
          <p class="it-desc">{{ it.description }}</p>

          <div class="stops-timeline" v-if="it.sites?.length">
            <div v-for="stop in it.sites.slice(0, 4)" :key="stop.id" class="stop-item">
              <div class="stop-dot" />
              <span class="stop-name">D{{ stop.day }} {{ stop.site?.name }}</span>
            </div>
            <div class="stop-more" v-if="it.sites.length > 4">
              +{{ it.sites.length - 4 }} 个点位
            </div>
          </div>
        </div>
      </div>

      <div v-if="!itineraries.length && !loading" class="empty-state">
        <el-empty description="还没有行程，快来规划吧！" />
      </div>
    </div>

    <!-- 新建行程弹窗 -->
    <el-dialog v-model="showCreate" title="新建行程" width="480px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="行程名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="天数"><el-input-number v-model="form.days" :min="1" /></el-form-item>
        <el-form-item label="描述"><el-input v-model="form.description" type="textarea" :rows="2" /></el-form-item>
        <el-form-item label="公开"><el-switch v-model="form.is_public" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreate = false">取消</el-button>
        <el-button type="primary" @click="createItinerary" :loading="creating">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { itineraryApi } from '@/api/common'

const loading = ref(false)
const creating = ref(false)
const itineraries = ref([])
const showCreate = ref(false)
const form = reactive({ name: '', days: 1, description: '', is_public: false })

const load = async () => {
  loading.value = true
  try {
    const res = await itineraryApi.getList()
    itineraries.value = res.data || []
  } finally { loading.value = false }
}

const createItinerary = async () => {
  if (!form.name) { ElMessage.warning('请输入行程名称'); return }
  creating.value = true
  try {
    await itineraryApi.create(form)
    ElMessage.success('行程创建成功')
    showCreate.value = false
    load()
  } finally { creating.value = false }
}

const deleteItinerary = async (id) => {
  await itineraryApi.delete(id)
  ElMessage.success('已删除')
  load()
}

onMounted(load)
</script>

<style lang="scss" scoped>
.section-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
.section-title { font-size: 18px; font-weight: bold; }
.itinerary-list { display: flex; flex-direction: column; gap: 16px; }
.itinerary-card {
  border: 1px solid #e0e0e0;
  border-radius: 12px;
  padding: 20px;
  transition: all 0.2s;
  &:hover { border-color: var(--primary); box-shadow: 0 4px 12px rgba(192,57,43,0.1); }
}
.it-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; h3 { font-size: 16px; } .it-actions { display: flex; align-items: center; gap: 8px; } }
.it-desc { color: #888; font-size: 13px; margin-bottom: 12px; }
.stops-timeline { display: flex; align-items: center; gap: 0; flex-wrap: wrap; }
.stop-item { display: flex; align-items: center; .stop-dot { width: 8px; height: 8px; border-radius: 50%; background: var(--primary); margin: 0 6px; } .stop-name { font-size: 13px; color: #555; margin-right: 6px; } }
.stop-more { font-size: 12px; color: #999; margin-left: 4px; }
</style>
