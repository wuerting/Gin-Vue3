<template>
  <div class="layout">
    <!-- 顶部导航 -->
    <header class="header">
      <div class="header-inner">
        <!-- Logo -->
        <router-link to="/" class="logo">
          <span class="logo-text">遵义红色旅游</span>
        </router-link>

        <!-- 主导航 -->
        <nav class="nav">
          <router-link to="/" :class="['nav-item', { active: $route.path === '/' }]">首页</router-link>
          <router-link to="/sites" :class="['nav-item', { active: $route.path.startsWith('/sites') }]">基地探索</router-link>
          <router-link to="/routes" :class="['nav-item', { active: $route.path.startsWith('/routes') }]">线路推荐</router-link>
          <router-link to="/map" :class="['nav-item', { active: $route.path === '/map' }]">地图导览</router-link>
          <router-link to="/activities" :class="['nav-item', { active: $route.path.startsWith('/activities') }]">活动报名</router-link>
          <router-link to="/articles" :class="['nav-item', { active: $route.path.startsWith('/articles') }]">红色资讯</router-link>
        </nav>

        <!-- 右侧操作 -->
        <div class="header-right">
          <!-- 搜索 -->
          <el-input
            v-model="searchKeyword"
            placeholder="搜索基地、路线..."
            class="search-input"
            @keyup.enter="handleSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>

          <!-- 用户菜单 -->
          <template v-if="userStore.isLoggedIn">
            <el-dropdown @command="handleUserMenu">
              <div class="user-avatar">
                <el-avatar :src="userStore.avatar" :size="36">
                  {{ userStore.nickname?.[0] }}
                </el-avatar>
                <span class="nickname">{{ userStore.nickname }}</span>
              </div>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="profile">个人中心</el-dropdown-item>
                  <el-dropdown-item command="favorites">我的收藏</el-dropdown-item>
                  <el-dropdown-item command="itineraries">我的行程</el-dropdown-item>
                  <el-dropdown-item v-if="userStore.isOperator" command="admin" divided>
                    后台管理
                  </el-dropdown-item>
                  <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
          <template v-else>
            <router-link to="/login">
              <el-button type="primary" size="small">登录</el-button>
            </router-link>
            <router-link to="/register">
              <el-button size="small" style="margin-left:8px">注册</el-button>
            </router-link>
          </template>
        </div>
      </div>
    </header>

    <!-- 主内容 -->
    <main class="main-content">
      <router-view />
    </main>

    <!-- 页脚 -->
    <footer class="footer">
      <div class="footer-inner">
        <div class="footer-col">
          <h3>遵义红色旅游推广平台</h3>
          <p>传承红色基因，弘扬长征精神</p>
          <p>让更多人了解遵义红色历史</p>
        </div>
        <div class="footer-col">
          <h4>快速导航</h4>
          <router-link to="/sites">基地探索</router-link>
          <router-link to="/routes">线路推荐</router-link>
          <router-link to="/map">地图导览</router-link>
          <router-link to="/articles">红色资讯</router-link>
        </div>
        <div class="footer-col">
          <h4>联系我们</h4>
          <p>服务热线：0851-12345678</p>
          <p>邮箱：contact@red-tourism.com</p>
          <p>地址：贵州省遵义市</p>
        </div>
      </div>
      <div class="footer-bottom">
        <p>© 2024 遵义市红色旅游基地推广平台 &nbsp;|&nbsp; 传承红色精神</p>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()
const searchKeyword = ref('')

const handleSearch = () => {
  if (!searchKeyword.value.trim()) return
  router.push({ path: '/search', query: { keyword: searchKeyword.value } })
  searchKeyword.value = ''
}

const handleUserMenu = (cmd) => {
  if (cmd === 'logout') {
    userStore.logout()
    ElMessage.success('已退出登录')
    router.push('/')
  } else if (cmd === 'admin') {
    router.push('/admin')
  } else if (cmd === 'profile') {
    router.push('/user/profile')
  } else if (cmd === 'favorites') {
    router.push('/user/favorites')
  } else if (cmd === 'itineraries') {
    router.push('/user/itineraries')
  }
}
</script>

<style lang="scss" scoped>
.layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  background: linear-gradient(90deg, #8b0000 0%, #c0392b 50%, #8b0000 100%);
  color: #fff;
  position: sticky;
  top: 0;
  z-index: 1000;
  box-shadow: 0 2px 8px rgba(0,0,0,0.3);
}

.header-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 16px;
  height: 64px;
  display: flex;
  align-items: center;
  gap: 24px;
}

.logo {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
  .logo-img { height: 36px; }
  .logo-text {
    font-size: 18px;
    font-weight: bold;
    color: #fff;
    letter-spacing: 2px;
    white-space: nowrap;
  }
}

.nav {
  display: flex;
  gap: 4px;
  flex: 1;
  .nav-item {
    padding: 6px 14px;
    border-radius: 4px;
    color: rgba(255,255,255,0.85);
    font-size: 15px;
    transition: all 0.2s;
    white-space: nowrap;
    &:hover, &.active {
      background: rgba(255,255,255,0.2);
      color: #fff;
    }
  }
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
  .search-input {
    width: 200px;
    :deep(.el-input__wrapper) {
      background: rgba(255,255,255,0.15);
      border: none;
      box-shadow: none;
    }
    :deep(.el-input__inner) { color: #fff; }
    :deep(.el-input__inner::placeholder) { color: rgba(255,255,255,0.6); }
    :deep(.el-input__prefix) { color: rgba(255,255,255,0.7); }
  }
}

.user-avatar {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  .nickname { color: #fff; font-size: 14px; }
}

.main-content {
  flex: 1;
}

.footer {
  background: #1a1a1a;
  color: #ccc;
  margin-top: auto;
}

.footer-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 40px 16px 24px;
  display: grid;
  grid-template-columns: 2fr 1fr 1fr;
  gap: 40px;

  h3 { color: #fff; font-size: 16px; margin-bottom: 12px; }
  h4 { color: #fff; font-size: 14px; margin-bottom: 12px; }
  p, a {
    display: block;
    color: #aaa;
    font-size: 13px;
    margin-bottom: 6px;
    &:hover { color: #e74c3c; }
  }
}

.footer-bottom {
  border-top: 1px solid #333;
  text-align: center;
  padding: 16px;
  color: #666;
  font-size: 13px;
}
</style>
