import { createRouter, createWebHistory } from 'vue-router'
import NProgress from 'nprogress'
import { useUserStore } from '@/stores/user'

const routes = [
  // ==================== 前台路由 ====================
  {
    path: '/',
    component: () => import('@/layouts/DefaultLayout.vue'),
    children: [
      { path: '', name: 'Home', component: () => import('@/views/home/HomePage.vue') },
      { path: 'sites', name: 'SiteList', component: () => import('@/views/sites/SiteList.vue') },
      { path: 'sites/:id', name: 'SiteDetail', component: () => import('@/views/sites/SiteDetail.vue') },
      { path: 'routes', name: 'RouteList', component: () => import('@/views/routes/RouteList.vue') },
      { path: 'routes/:id', name: 'RouteDetail', component: () => import('@/views/routes/RouteDetail.vue') },
      { path: 'articles', name: 'ArticleList', component: () => import('@/views/articles/ArticleList.vue') },
      { path: 'articles/:id', name: 'ArticleDetail', component: () => import('@/views/articles/ArticleDetail.vue') },
      { path: 'activities', name: 'ActivityList', component: () => import('@/views/activities/ActivityList.vue') },
      { path: 'activities/:id', name: 'ActivityDetail', component: () => import('@/views/activities/ActivityDetail.vue') },
      { path: 'map', name: 'MapView', component: () => import('@/views/map/MapView.vue') },
      { path: 'search', name: 'SearchResult', component: () => import('@/views/home/SearchResult.vue') },
      // 用户中心（需登录）
      {
        path: 'user',
        component: () => import('@/views/user/UserCenter.vue'),
        meta: { requiresAuth: true },
        children: [
          { path: '', redirect: '/user/profile' },
          { path: 'profile', name: 'UserProfile', component: () => import('@/views/user/UserProfile.vue') },
          { path: 'favorites', name: 'UserFavorites', component: () => import('@/views/user/UserFavorites.vue') },
          { path: 'comments', name: 'UserComments', component: () => import('@/views/user/UserComments.vue') },
          { path: 'itineraries', name: 'UserItineraries', component: () => import('@/views/user/UserItineraries.vue') },
          { path: 'registrations', name: 'UserRegistrations', component: () => import('@/views/user/UserRegistrations.vue') },
        ],
      },
    ],
  },

  // 登录 / 注册
  { path: '/login', name: 'Login', component: () => import('@/views/user/LoginPage.vue') },
  { path: '/register', name: 'Register', component: () => import('@/views/user/RegisterPage.vue') },

  // ==================== 后台路由 ====================
  {
    path: '/admin',
    component: () => import('@/layouts/AdminLayout.vue'),
    meta: { requiresAuth: true, requiresAdmin: true },
    children: [
      { path: '', redirect: '/admin/dashboard' },
      { path: 'dashboard', name: 'AdminDashboard', component: () => import('@/views/admin/Dashboard.vue') },
      { path: 'sites', name: 'AdminSites', component: () => import('@/views/admin/SiteManage.vue') },
      { path: 'sites/create', name: 'AdminSiteCreate', component: () => import('@/views/admin/SiteForm.vue') },
      { path: 'sites/:id/edit', name: 'AdminSiteEdit', component: () => import('@/views/admin/SiteForm.vue') },
      { path: 'routes', name: 'AdminRoutes', component: () => import('@/views/admin/RouteManage.vue') },
      { path: 'articles', name: 'AdminArticles', component: () => import('@/views/admin/ArticleManage.vue') },
      { path: 'articles/create', name: 'AdminArticleCreate', component: () => import('@/views/admin/ArticleForm.vue') },
      { path: 'articles/:id/edit', name: 'AdminArticleEdit', component: () => import('@/views/admin/ArticleForm.vue') },
      { path: 'activities', name: 'AdminActivities', component: () => import('@/views/admin/ActivityManage.vue') },
      { path: 'comments', name: 'AdminComments', component: () => import('@/views/admin/CommentManage.vue') },
      { path: 'users', name: 'AdminUsers', component: () => import('@/views/admin/UserManage.vue') },
      { path: 'banners', name: 'AdminBanners', component: () => import('@/views/admin/BannerManage.vue') },
      { path: 'dict', name: 'AdminDict', component: () => import('@/views/admin/DictManage.vue') },
      { path: 'logs', name: 'AdminLogs', component: () => import('@/views/admin/LogManage.vue') },
    ],
  },

  // 404
  { path: '/:pathMatch(.*)*', name: 'NotFound', component: () => import('@/views/NotFound.vue') },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

router.beforeEach((to, from, next) => {
  NProgress.start()
  const userStore = useUserStore()

  if (to.meta.requiresAuth && !userStore.isLoggedIn) {
    next({ path: '/login', query: { redirect: to.fullPath } })
    return
  }
  if (to.meta.requiresAdmin && !userStore.isOperator) {
    next('/')
    return
  }
  next()
})

router.afterEach(() => {
  NProgress.done()
})

export default router
