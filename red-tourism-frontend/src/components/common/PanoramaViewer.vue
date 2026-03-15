<template>
  <div class="panorama-container">
    <div v-if="loading" class="panorama-loading">
      <el-icon class="loading-icon"><Loading /></el-icon>
      <p>正在加载全景图...</p>
    </div>
    <iframe
      v-show="!loading"
      :src="pannellumUrl"
      class="pannellum-frame"
      frameborder="0"
      allowfullscreen
      @load="onFrameLoad"
    />
    <div class="panorama-hint">
      <el-icon><InfoFilled /></el-icon>
      拖拽鼠标或使用触控旋转视角 | 滚轮缩放
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  imageUrl: {
    type: String,
    required: true,
  },
})

const loading = ref(true)

const pannellumUrl = computed(() => {
  // 只使用 Pannellum standalone viewer 支持的 URL hash 参数
  const params = [
    `panorama=${encodeURIComponent(props.imageUrl)}`,
    'autoLoad=true',
    'autoRotate=-2',
  ].join('&')
  return `https://unpkg.com/pannellum@2.5.6/build/pannellum.htm#${params}`
})

const onFrameLoad = () => {
  loading.value = false
}
</script>

<style scoped>
.panorama-container {
  position: relative;
  width: 100%;
  height: 480px;
  border-radius: 8px;
  overflow: hidden;
  background: #111;
}

.pannellum-frame {
  width: 100%;
  height: 100%;
  display: block;
  border: none;
}

.panorama-loading {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: #111;
  color: #fff;
  gap: 12px;
  font-size: 14px;
  z-index: 10;
}

.loading-icon {
  font-size: 40px;
  animation: spin 1s linear infinite;
  color: #e74c3c;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.panorama-hint {
  position: absolute;
  bottom: 8px;
  left: 50%;
  transform: translateX(-50%);
  background: rgba(0, 0, 0, 0.55);
  color: rgba(255, 255, 255, 0.85);
  font-size: 12px;
  padding: 4px 14px;
  border-radius: 20px;
  display: flex;
  align-items: center;
  gap: 6px;
  pointer-events: none;
  white-space: nowrap;
  z-index: 20;
}
</style>
