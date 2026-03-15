<<<<<<< HEAD
# 遵义市红色旅游基地推广平台

基于 **Gin + Vue 3** 的全栈 Web 应用，实现遵义市红色旅游资源的数字化推广。

## 技术栈

### 后端
- **Go 1.21** + **Gin** 高性能 HTTP 框架
- **GORM** + **MySQL 8.0** 数据持久化
- **JWT** 身份认证 + RBAC 权限控制
- **Swagger** API 文档

### 前端
- **Vue 3** + **Vite 5** 现代前端工程化
- **Element Plus** UI 组件库
- **Pinia** 状态管理
- **Vue Router 4** 路由管理
- **Axios** HTTP 客户端
- **高德地图 JS API** 地图导览

## 核心功能

### 前台（游客/注册用户）
| 模块 | 功能 |
|------|------|
| 首页 | 轮播 Banner、分类入口、热门推荐、精品路线、最新资讯 |
| 基地探索 | 列表/筛选/排序、详情页、图集、历史背景、周边推荐 |
| 地图导览 | 高德地图点位展示、基地筛选、一键导航 |
| 路线推荐 | 主题路线、时间线行程、地图预览 |
| 红色资讯 | 公告/新闻/攻略/动态分类浏览 |
| 活动报名 | 活动列表、在线报名、名额管理 |
| 用户中心 | 收藏、行程规划、评价管理、报名记录 |

### 后台管理（运营/管理员）
| 模块 | 功能 |
|------|------|
| 数据看板 | 统计卡片、热门基地排行、最新评论 |
| 基地管理 | CRUD、上下架、推荐位、坐标设置 |
| 路线管理 | 路线编辑、点位管理 |
| 资讯管理 | 富文本发布、分类、置顶 |
| 活动管理 | 活动发布、报名名单查看 |
| 评论管理 | 显示/隐藏审核 |
| 用户管理 | 角色分配、账号启用/禁用 |
| Banner管理 | 首页轮播配置 |

## 快速启动

### 1. 准备环境
```bash
# 安装 Go 1.21+
# 安装 Node.js 18+
# 启动 MySQL 8.0
```

### 2. 初始化数据库
```sql
CREATE DATABASE red_tourism CHARACTER SET utf8mb4;
-- 执行初始化脚本
SOURCE red-tourism-backend/scripts/init.sql;
```

### 3. 启动后端
```bash
cd red-tourism-backend

# 修改配置文件
vim config/config.yaml  # 修改数据库密码等

# 安装依赖并运行
go mod tidy
go run cmd/main.go

# 后端运行在 http://localhost:8080
```

### 4. 启动前端
```bash
cd red-tourism-frontend

# 安装依赖
npm install

# 修改高德地图 Key
# 编辑 index.html 中的 YOUR_AMAP_KEY

# 运行开发服务器
npm run dev

# 前台访问 http://localhost:5173
# 后台访问 http://localhost:5173/admin
```

### 5. 默认账号
| 账号 | 密码 | 角色 |
|------|------|------|
| admin | password | 管理员 |
| operator | password | 运营员 |

## 项目结构

```
├── red-tourism-backend/          # Go 后端
│   ├── cmd/main.go               # 程序入口
│   ├── config/                   # 配置文件
│   ├── internal/
│   │   ├── database/             # 数据库连接
│   │   ├── handlers/             # HTTP 处理器（控制器）
│   │   ├── middleware/           # JWT / CORS / 日志中间件
│   │   ├── models/               # 数据库模型
│   │   └── router/               # 路由注册
│   ├── pkg/
│   │   ├── jwt/                  # JWT 工具
│   │   ├── response/             # 统一响应格式
│   │   └── upload/               # 文件上传
│   └── scripts/init.sql          # 数据库初始化脚本
│
└── red-tourism-frontend/          # Vue 3 前端
    ├── src/
    │   ├── api/                   # Axios API 封装
    │   ├── assets/styles/         # 全局样式
    │   ├── components/common/     # 公共组件
    │   ├── layouts/               # 布局（前台/后台）
    │   ├── router/                # 路由配置
    │   ├── stores/                # Pinia 状态管理
    │   └── views/                 # 页面组件
    │       ├── home/              # 首页 / 搜索
    │       ├── sites/             # 基地列表/详情
    │       ├── routes/            # 路线列表/详情
    │       ├── articles/          # 资讯
    │       ├── activities/        # 活动
    │       ├── map/               # 地图导览
    │       ├── user/              # 用户中心
    │       └── admin/             # 后台管理
    └── vite.config.js
```

## API 说明

后端提供 RESTful API，基础路径 `/api/v1`：

- **公开接口**：`GET /sites`, `GET /routes`, `GET /articles` 等
- **认证接口**：`POST /auth/login`, `POST /auth/register`
- **用户接口**（需 JWT）：`/user/`, `/favorites`, `/itineraries` 等
- **管理接口**（需管理员）：`/admin/` 前缀

## 注意事项

1. **高德地图 Key**：在 [高德开放平台](https://lbs.amap.com/) 申请，替换 `index.html` 中的 `YOUR_AMAP_KEY`
2. **上传目录**：后端自动创建 `./uploads/` 目录存储上传文件
3. **密码加密**：使用 bcrypt 加密，初始密码为 `password`，正式部署前请修改
4. **跨域配置**：开发环境已配置 Vite proxy，生产部署配置 Nginx 反向代理
=======
# Gin-Vue3
基于Gin+Vue的遵义市红色旅游基地推广平台设计与实现
>>>>>>> 425255584338e02050b349a3a752a8240800eded
