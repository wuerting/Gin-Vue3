package handlers

import (
	"fmt"
	"strconv"
	"time"

	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/models"
	"red-tourism-backend/pkg/response"
	"red-tourism-backend/pkg/upload"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// GetDistricts 获取区县列表
func GetDistricts(c *gin.Context) {
	var districts []models.District
	database.DB.Order("sort ASC").Find(&districts)
	response.Success(c, districts)
}

// GetCategories 获取分类列表
func GetCategories(c *gin.Context) {
	var categories []models.Category
	database.DB.Order("sort ASC").Find(&categories)
	response.Success(c, categories)
}

// GetTags 获取标签列表
func GetTags(c *gin.Context) {
	var tags []models.Tag
	database.DB.Find(&tags)
	response.Success(c, tags)
}

// Search 全站搜索
func Search(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		response.BadRequest(c, "搜索关键词不能为空")
		return
	}

	var sites []models.Site
	database.DB.Where("status = 1 AND (name LIKE ? OR description LIKE ?)",
		"%"+keyword+"%", "%"+keyword+"%").
		Preload("District").Preload("Category").
		Limit(5).Find(&sites)

	var routes []models.Route
	database.DB.Where("status = 1 AND name LIKE ?", "%"+keyword+"%").
		Limit(5).Find(&routes)

	var articles []models.Article
	database.DB.Where("status = 1 AND title LIKE ?", "%"+keyword+"%").
		Limit(5).Find(&articles)

	response.Success(c, gin.H{
		"sites":    sites,
		"routes":   routes,
		"articles": articles,
	})
}

// UploadFile 通用文件上传
func UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请选择文件")
		return
	}

	url, err := upload.SaveFile(file)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}

	response.Success(c, gin.H{"url": url})
}

// GetDashboard 后台数据看板
func GetDashboard(c *gin.Context) {
	var siteCount, articleCount, activityCount, userCount, routeCount, commentCount int64
	database.DB.Model(&models.Site{}).Where("status = 1").Count(&siteCount)
	database.DB.Model(&models.Article{}).Where("status = 1").Count(&articleCount)
	database.DB.Model(&models.Activity{}).Where("status > 0").Count(&activityCount)
	database.DB.Model(&models.User{}).Count(&userCount)
	database.DB.Model(&models.Route{}).Where("status = 1").Count(&routeCount)
	database.DB.Model(&models.Comment{}).Where("status = 1").Count(&commentCount)

	// 热门基地 TOP5（按浏览量）
	var topSites []models.Site
	database.DB.Where("status = 1").Preload("District").
		Order("view_count DESC").Limit(5).Find(&topSites)

	// 热门路线 TOP5（按浏览量）
	var topRoutes []models.Route
	database.DB.Where("status = 1").Order("view_count DESC").Limit(5).Find(&topRoutes)

	// 最新评论
	var latestComments []models.Comment
	database.DB.Where("status = 1").Preload("User").
		Order("created_at DESC").Limit(8).Find(&latestComments)

	// 总浏览量
	var totalViews int64
	database.DB.Model(&models.Site{}).Select("COALESCE(SUM(view_count), 0)").Scan(&totalViews)

	// 待审核评论数
	var pendingComments int64
	database.DB.Model(&models.Comment{}).Where("status = 0").Count(&pendingComments)

	response.Success(c, gin.H{
		"counts": gin.H{
			"sites":            siteCount,
			"articles":         articleCount,
			"activities":       activityCount,
			"users":            userCount,
			"routes":           routeCount,
			"comments":         commentCount,
			"total_views":      totalViews,
			"pending_comments": pendingComments,
		},
		"top_sites":       topSites,
		"top_routes":      topRoutes,
		"latest_comments": latestComments,
	})
}

// AdminGetUsers 后台用户列表（支持分页、关键字搜索、角色过滤）
func AdminGetUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	keyword := c.Query("keyword")
	role := c.Query("role")

	db := database.DB.Model(&models.User{})
	if keyword != "" {
		db = db.Where("username LIKE ? OR nickname LIKE ? OR email LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if role != "" {
		db = db.Where("role = ?", role)
	}

	var total int64
	db.Count(&total)

	var users []models.User
	db.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&users)

	response.SuccessPage(c, users, total, page, pageSize)
}

// AdminCreateUser 管理员创建用户
func AdminCreateUser(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required,min=3,max=20"`
		Password string `json:"password" binding:"required,min=6"`
		Nickname string `json:"nickname"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
		Role     string `json:"role"`
		Status   *int   `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	var existing models.User
	if err := database.DB.Where("username = ?", req.Username).First(&existing).Error; err == nil {
		response.Fail(c, 400, "用户名已存在")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.ServerError(c, err)
		return
	}

	role := req.Role
	if role == "" {
		role = "user"
	}
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	nickname := req.Nickname
	if nickname == "" {
		nickname = req.Username
	}

	user := models.User{
		Username: req.Username,
		Password: string(hash),
		Nickname: nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Role:     role,
		Status:   status,
	}
	if user.Email == "" {
		// email 字段有唯一索引，空字符串会冲突，生成占位邮箱
		user.Email = fmt.Sprintf("%s_%d@local.red", user.Username, time.Now().Unix())
	}
	if err := database.DB.Create(&user).Error; err != nil {
		response.ServerError(c, err)
		return
	}
	response.Success(c, user)
}

// AdminUpdateUser 更新用户信息/角色/状态
func AdminUpdateUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		response.NotFound(c, "用户不存在")
		return
	}

	var req struct {
		Nickname *string `json:"nickname"`
		Email    *string `json:"email"`
		Phone    *string `json:"phone"`
		Role     *string `json:"role"`
		Status   *int    `json:"status"`
		Password *string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	updates := map[string]interface{}{}
	if req.Nickname != nil {
		updates["nickname"] = *req.Nickname
	}
	if req.Email != nil && *req.Email != "" {
		updates["email"] = *req.Email
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.Role != nil && *req.Role != "" {
		updates["role"] = *req.Role
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.Password != nil && *req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			response.ServerError(c, err)
			return
		}
		updates["password"] = string(hash)
	}

	if len(updates) == 0 {
		response.SuccessWithMsg(c, "无变更", nil)
		return
	}
	if err := database.DB.Model(&models.User{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		response.ServerError(c, err)
		return
	}
	response.SuccessWithMsg(c, "更新成功", nil)
}

// AdminDeleteUser 删除用户
func AdminDeleteUser(c *gin.Context) {
	id := c.Param("id")
	currentUserID, _ := c.Get("userID")
	if uid, ok := currentUserID.(uint); ok && strconv.FormatUint(uint64(uid), 10) == id {
		response.Fail(c, 400, "不能删除当前登录账号")
		return
	}
	if err := database.DB.Delete(&models.User{}, id).Error; err != nil {
		response.ServerError(c, err)
		return
	}
	response.SuccessWithMsg(c, "删除成功", nil)
}

// AdminCreateDistrict 创建区县
func AdminCreateDistrict(c *gin.Context) {
	var district models.District
	if err := c.ShouldBindJSON(&district); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	database.DB.Create(&district)
	response.Success(c, district)
}

// AdminUpdateDistrict 更新区县
func AdminUpdateDistrict(c *gin.Context) {
	id := c.Param("id")
	var district models.District
	if err := database.DB.First(&district, id).Error; err != nil {
		response.NotFound(c, "区县不存在")
		return
	}
	c.ShouldBindJSON(&district)
	database.DB.Save(&district)
	response.Success(c, district)
}

// AdminDeleteDistrict 删除区县
func AdminDeleteDistrict(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&models.District{}, id)
	response.SuccessWithMsg(c, "删除成功", nil)
}

// AdminCreateCategory 创建分类
func AdminCreateCategory(c *gin.Context) {
	var category models.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	database.DB.Create(&category)
	response.Success(c, category)
}

// AdminUpdateCategory 更新分类
func AdminUpdateCategory(c *gin.Context) {
	id := c.Param("id")
	var category models.Category
	if err := database.DB.First(&category, id).Error; err != nil {
		response.NotFound(c, "分类不存在")
		return
	}
	c.ShouldBindJSON(&category)
	database.DB.Save(&category)
	response.Success(c, category)
}

// AdminDeleteCategory 删除分类
func AdminDeleteCategory(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&models.Category{}, id)
	response.SuccessWithMsg(c, "删除成功", nil)
}

// AdminCreateTag 创建标签
func AdminCreateTag(c *gin.Context) {
	var tag models.Tag
	if err := c.ShouldBindJSON(&tag); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	database.DB.Create(&tag)
	response.Success(c, tag)
}

// AdminUpdateTag 更新标签
func AdminUpdateTag(c *gin.Context) {
	id := c.Param("id")
	var tag models.Tag
	if err := database.DB.First(&tag, id).Error; err != nil {
		response.NotFound(c, "标签不存在")
		return
	}
	c.ShouldBindJSON(&tag)
	database.DB.Save(&tag)
	response.Success(c, tag)
}

// AdminDeleteTag 删除标签
func AdminDeleteTag(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&models.Tag{}, id)
	response.SuccessWithMsg(c, "删除成功", nil)
}

// AdminGetOperationLogs 获取操作日志列表
func AdminGetOperationLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	module := c.Query("module")
	username := c.Query("username")

	query := database.DB.Model(&models.OperationLog{})
	if module != "" {
		query = query.Where("module = ?", module)
	}
	if username != "" {
		query = query.Where("username LIKE ?", "%"+username+"%")
	}

	var total int64
	query.Count(&total)

	var logs []models.OperationLog
	query.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&logs)

	response.SuccessPage(c, logs, total, page, pageSize)
}
