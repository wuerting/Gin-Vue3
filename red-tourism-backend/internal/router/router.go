package router

import (
	"fmt"
	"net/http"

	"red-tourism-backend/config"
	"red-tourism-backend/internal/handlers"
	"red-tourism-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	gin.SetMode(config.GlobalConfig.Server.Mode)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Cors())

	// 设置文件上传大小限制为800MB
	r.MaxMultipartMemory = 800 << 20 // 800MB

	// 静态文件服务（上传文件）
	r.Static("/uploads", "./uploads")

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")

	// ==================== 公开接口 ====================
	public := v1.Group("")
	public.Use(middleware.JWTOptional())
	{
		// 认证
		public.POST("/auth/register", handlers.Register)
		public.POST("/auth/login", handlers.Login)

		// 基地
		public.GET("/sites", handlers.GetSites)
		public.GET("/sites/map", handlers.GetMapSites)
		public.GET("/sites/recommend", handlers.GetRecommendSites)
		public.GET("/sites/:id", handlers.GetSiteDetail)

		// 路线
		public.GET("/routes", handlers.GetRoutes)
		public.GET("/routes/:id", handlers.GetRouteDetail)

		// 资讯
		public.GET("/articles", handlers.GetArticles)
		public.GET("/articles/:id", handlers.GetArticleDetail)

		// 活动
		public.GET("/activities", handlers.GetActivities)
		public.GET("/activities/:id", handlers.GetActivityDetail)

		// 评论
		public.GET("/comments", handlers.GetComments)

		// 通用
		public.GET("/banners", handlers.GetBanners)
		public.GET("/districts", handlers.GetDistricts)
		public.GET("/categories", handlers.GetCategories)
		public.GET("/tags", handlers.GetTags)
		public.GET("/search", handlers.Search)
	}

	// ==================== 需要登录的接口 ====================
	auth := v1.Group("")
	auth.Use(middleware.JWTAuth())
	auth.Use(middleware.OperationLog())
	{
		// 用户
		auth.GET("/user/profile", handlers.GetProfile)
		auth.PUT("/user/profile", handlers.UpdateProfile)
		auth.PUT("/user/password", handlers.ChangePassword)

		// 收藏
		auth.POST("/favorites", handlers.ToggleFavorite)
		auth.GET("/favorites", handlers.GetMyFavorites)

		// 评论
		auth.POST("/comments", handlers.CreateComment)
		auth.DELETE("/comments/:id", handlers.DeleteComment)
		auth.GET("/user/comments", handlers.GetMyComments)

		// 行程
		auth.GET("/itineraries", handlers.GetMyItineraries)
		auth.POST("/itineraries", handlers.CreateItinerary)
		auth.PUT("/itineraries/:id", handlers.UpdateItinerary)
		auth.DELETE("/itineraries/:id", handlers.DeleteItinerary)
		auth.POST("/itineraries/:id/sites", handlers.AddItinerarySite)

		// 活动报名
		auth.POST("/activities/:id/register", handlers.RegisterActivity)
		auth.GET("/my/registrations", handlers.GetMyRegistrations)

		// 上传
		auth.POST("/upload", handlers.UploadFile)
	}

	// ==================== 后台管理接口 ====================
	admin := v1.Group("/admin")
	admin.Use(middleware.JWTAuth())
	admin.Use(middleware.OperatorRequired())
	admin.Use(middleware.OperationLog())
	{
		// 数据看板
		admin.GET("/dashboard", handlers.GetDashboard)

		// 基地管理
		admin.GET("/sites", handlers.AdminGetSites)
		admin.POST("/sites", handlers.AdminCreateSite)
		admin.PUT("/sites/:id", handlers.AdminUpdateSite)
		admin.DELETE("/sites/:id", handlers.AdminDeleteSite)
		admin.PATCH("/sites/:id/status", handlers.AdminUpdateSiteStatus)

		// 路线管理
		admin.GET("/routes", handlers.AdminGetRoutes)
		admin.POST("/routes", handlers.AdminCreateRoute)
		admin.PUT("/routes/:id", handlers.AdminUpdateRoute)
		admin.DELETE("/routes/:id", handlers.AdminDeleteRoute)

		// 资讯管理
		admin.GET("/articles", handlers.AdminGetArticles)
		admin.POST("/articles", handlers.AdminCreateArticle)
		admin.PUT("/articles/:id", handlers.AdminUpdateArticle)
		admin.DELETE("/articles/:id", handlers.AdminDeleteArticle)

		// 活动管理
		admin.GET("/activities", handlers.AdminGetActivities)
		admin.POST("/activities", handlers.AdminCreateActivity)
		admin.PUT("/activities/:id", handlers.AdminUpdateActivity)
		admin.DELETE("/activities/:id", handlers.AdminDeleteActivity)
		admin.GET("/activities/:id/registrations", handlers.AdminGetRegistrations)

		// 评论管理
		admin.GET("/comments", handlers.AdminGetComments)
		admin.PATCH("/comments/:id/status", handlers.AdminUpdateCommentStatus)
		admin.DELETE("/comments/:id", handlers.DeleteComment)

		// Banner管理
		admin.GET("/banners", handlers.AdminGetBanners)
		admin.POST("/banners", handlers.AdminCreateBanner)
		admin.PUT("/banners/:id", handlers.AdminUpdateBanner)
		admin.DELETE("/banners/:id", handlers.AdminDeleteBanner)

		// 字典管理（需管理员权限）
		adminOnly := admin.Group("")
		adminOnly.Use(middleware.AdminRequired())
		{
			adminOnly.GET("/users", handlers.AdminGetUsers)
			adminOnly.POST("/users", handlers.AdminCreateUser)
			adminOnly.PATCH("/users/:id", handlers.AdminUpdateUser)
			adminOnly.DELETE("/users/:id", handlers.AdminDeleteUser)

			// 区县字典
			adminOnly.POST("/districts", handlers.AdminCreateDistrict)
			adminOnly.PUT("/districts/:id", handlers.AdminUpdateDistrict)
			adminOnly.DELETE("/districts/:id", handlers.AdminDeleteDistrict)

			// 分类字典
			adminOnly.POST("/categories", handlers.AdminCreateCategory)
			adminOnly.PUT("/categories/:id", handlers.AdminUpdateCategory)
			adminOnly.DELETE("/categories/:id", handlers.AdminDeleteCategory)

			// 标签字典
			adminOnly.POST("/tags", handlers.AdminCreateTag)
			adminOnly.PUT("/tags/:id", handlers.AdminUpdateTag)
			adminOnly.DELETE("/tags/:id", handlers.AdminDeleteTag)

			// 操作日志
			adminOnly.GET("/logs", handlers.AdminGetOperationLogs)
		}
	}

	return r
}

func Run(r *gin.Engine) {
	port := config.GlobalConfig.Server.Port
	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("服务启动，端口: %d\n", port)
	if err := r.Run(addr); err != nil {
		panic(err)
	}
}
