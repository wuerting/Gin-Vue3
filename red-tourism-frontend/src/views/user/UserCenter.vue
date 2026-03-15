<template>
  <div class="user-center page-container">
    <div class="user-layout">
      <!-- 左侧个人信息 -->
      <aside class="user-sidebar">
        <div class="user-profile-card">
          <el-avatar :src="userStore.avatar" :size="80" class="avatar">
            {{ userStore.nickname?.[0] }}
          </el-avatar>
          <div class="user-name">{{ userStore.nickname }}</div>
          <div class="user-role">
            <el-tag size="small" :type="userStore.isAdmin ? 'danger' : ''">
              {{ userStore.isAdmin ? '管理员' : '普通用户' }}
            </el-tag>
          </div>
        </div>

        <el-menu :default-active="$route.path" router class="user-menu">
          <el-menu-item index="/user/profile">
            <el-icon><User /></el-icon><span>个人资料</span>
          </el-menu-item>
          <el-menu-item index="/user/favorites">
            <el-icon><Star /></el-icon><span>我的收藏</span>
          </el-menu-item>
          <el-menu-item index="/user/itineraries">
            <el-icon><MapLocation /></el-icon><span>我的行程</span>
          </el-menu-item>
          <el-menu-item index="/user/comments">
            <el-icon><ChatDotRound /></el-icon><span>我的评价</span>
          </el-menu-item>
          <el-menu-item index="/user/registrations">
            <el-icon><Calendar /></el-icon><span>我的报名</span>
          </el-menu-item>
        </el-menu>
      </aside>

      <!-- 右侧内容 -->
      <main class="user-main">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup>
import { useUserStore } from '@/stores/user'
const userStore = useUserStore()
</script>

<style lang="scss" scoped>
.user-center { padding: 24px 16px; }
.user-layout { display: grid; grid-template-columns: 220px 1fr; gap: 24px; align-items: start; }
.user-sidebar {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: var(--shadow);
}
.user-profile-card {
  padding: 32px 20px 20px;
  text-align: center;
  background: linear-gradient(180deg, #c0392b 0%, #e74c3c 100%);
  .avatar { margin-bottom: 12px; border: 3px solid rgba(255,255,255,0.5); }
  .user-name { font-size: 18px; font-weight: bold; color: #fff; margin-bottom: 8px; }
}
.user-menu { border-right: none; }
.user-main { background: #fff; border-radius: 12px; padding: 24px; box-shadow: var(--shadow); min-height: 500px; }
</style>
