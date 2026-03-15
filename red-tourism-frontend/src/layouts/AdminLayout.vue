<template>
  <div class="admin-layout">
    <!-- 侧边栏 -->
    <aside :class="['sidebar', { collapsed }]">
      <div class="sidebar-header">
        <span v-if="!collapsed" class="title">后台管理</span>
        <el-icon v-else class="logo-icon"><Flag /></el-icon>
      </div>

      <el-menu
        :default-active="$route.path"
        router
        :collapse="collapsed"
        background-color="#1a1a2e"
        text-color="#ccc"
        active-text-color="#e74c3c"
      >
        <el-menu-item index="/admin/dashboard">
          <el-icon><DataBoard /></el-icon><span>数据看板</span>
        </el-menu-item>
        <el-menu-item index="/admin/sites">
          <el-icon><Location /></el-icon><span>基地管理</span>
        </el-menu-item>
        <el-menu-item index="/admin/routes">
          <el-icon><MapLocation /></el-icon><span>路线管理</span>
        </el-menu-item>
        <el-menu-item index="/admin/articles">
          <el-icon><Document /></el-icon><span>资讯管理</span>
        </el-menu-item>
        <el-menu-item index="/admin/activities">
          <el-icon><Calendar /></el-icon><span>活动管理</span>
        </el-menu-item>
        <el-menu-item index="/admin/comments">
          <el-icon><ChatDotRound /></el-icon><span>评论管理</span>
        </el-menu-item>
        <el-menu-item index="/admin/banners">
          <el-icon><Picture /></el-icon><span>Banner管理</span>
        </el-menu-item>
        <el-menu-item index="/admin/users" v-if="userStore.isAdmin">
          <el-icon><User /></el-icon><span>用户管理</span>
        </el-menu-item>
        <el-menu-item index="/admin/dict" v-if="userStore.isAdmin">
          <el-icon><Setting /></el-icon><span>字典配置</span>
        </el-menu-item>
        <el-menu-item index="/admin/logs" v-if="userStore.isAdmin">
          <el-icon><List /></el-icon><span>操作日志</span>
        </el-menu-item>
      </el-menu>
    </aside>

    <!-- 主区域 -->
    <div class="admin-main">
      <!-- 顶栏 -->
      <header class="admin-header">
        <el-icon class="collapse-btn" @click="collapsed = !collapsed">
          <component :is="collapsed ? 'Expand' : 'Fold'" />
        </el-icon>

        <!-- 面包屑 -->
        <el-breadcrumb separator="/">
          <el-breadcrumb-item :to="{ path: '/admin/dashboard' }">后台</el-breadcrumb-item>
          <el-breadcrumb-item>{{ currentPageTitle }}</el-breadcrumb-item>
        </el-breadcrumb>

        <div class="header-right">
          <el-dropdown @command="handleCmd">
            <div class="user-info">
              <el-avatar :size="32">{{ userStore.nickname?.[0] }}</el-avatar>
              <span>{{ userStore.nickname }}</span>
              <el-icon><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="home">回到前台</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>

      <!-- 内容 -->
      <div class="admin-content">
        <router-view />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const collapsed = ref(false)

const titleMap = {
  '/admin/dashboard': '数据看板',
  '/admin/sites': '基地管理',
  '/admin/routes': '路线管理',
  '/admin/articles': '资讯管理',
  '/admin/activities': '活动管理',
  '/admin/comments': '评论管理',
  '/admin/users': '用户管理',
  '/admin/banners': 'Banner管理',
  '/admin/dict': '字典配置',
  '/admin/logs': '操作日志',
}

const currentPageTitle = computed(() => {
  for (const [key, val] of Object.entries(titleMap)) {
    if (route.path.startsWith(key)) return val
  }
  return '管理后台'
})

const handleCmd = (cmd) => {
  if (cmd === 'logout') {
    userStore.logout()
    ElMessage.success('已退出登录')
    router.push('/login')
  } else if (cmd === 'home') {
    router.push('/')
  }
}
</script>

<style lang="scss" scoped>
.admin-layout {
  display: flex;
  min-height: 100vh;
  background: #f0f2f5;
}

.sidebar {
  width: 220px;
  min-height: 100vh;
  background: #1a1a2e;
  transition: width 0.3s;
  flex-shrink: 0;
  &.collapsed { width: 64px; }
}

.sidebar-header {
  height: 60px;
  display: flex;
  align-items: center;
  padding: 0 16px;
  gap: 10px;
  border-bottom: 1px solid rgba(255,255,255,0.1);
  .logo { height: 32px; }
  .title { color: #fff; font-size: 16px; font-weight: bold; white-space: nowrap; }
  .logo-icon { color: #e74c3c; font-size: 24px; }
}

.el-menu {
  border-right: none;
}

.admin-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.admin-header {
  height: 60px;
  background: #fff;
  display: flex;
  align-items: center;
  padding: 0 24px;
  gap: 16px;
  box-shadow: 0 1px 4px rgba(0,0,0,0.1);

  .collapse-btn {
    font-size: 20px;
    cursor: pointer;
    color: #666;
    &:hover { color: #e74c3c; }
  }

  .header-right { margin-left: auto; }

  .user-info {
    display: flex;
    align-items: center;
    gap: 8px;
    cursor: pointer;
    font-size: 14px;
    color: #333;
  }
}

.admin-content {
  flex: 1;
  padding: 24px;
  overflow: auto;
}
</style>
