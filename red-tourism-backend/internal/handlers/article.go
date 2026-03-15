package handlers

import (
	"strconv"
	"time"

	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/models"
	"red-tourism-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetArticles 获取资讯列表
func GetArticles(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	keyword := c.Query("keyword")
	category := c.Query("category") // news | guide | notice | dynamic

	db := database.DB.Model(&models.Article{}).Where("status = 1")
	if keyword != "" {
		db = db.Where("title LIKE ?", "%"+keyword+"%")
	}
	if category != "" {
		db = db.Where("category = ?", category)
	}

	var total int64
	db.Count(&total)

	var articles []models.Article
	db.Preload("Author", func(db *gorm.DB) *gorm.DB {
		return db.Select("id, nickname, avatar")
	}).Order("is_top DESC, publish_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&articles)

	response.SuccessPage(c, articles, total, page, pageSize)
}

// GetArticleDetail 获取资讯详情
func GetArticleDetail(c *gin.Context) {
	id := c.Param("id")
	var article models.Article
	if err := database.DB.Preload("Author").First(&article, id).Error; err != nil {
		response.NotFound(c, "资讯不存在")
		return
	}
	database.DB.Model(&article).UpdateColumn("view_count", article.ViewCount+1)
	// 重新获取更新后的值
	database.DB.First(&article, id)

	// 相关资讯
	var related []models.Article
	database.DB.Where("category = ? AND id != ? AND status = 1", article.Category, article.ID).
		Limit(5).Order("publish_at DESC").Find(&related)

	response.Success(c, gin.H{
		"article": article,
		"related": related,
	})
}

// AdminGetArticles 后台资讯列表
func AdminGetArticles(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	keyword := c.Query("keyword")
	category := c.Query("category")

	db := database.DB.Model(&models.Article{})
	if keyword != "" {
		db = db.Where("title LIKE ?", "%"+keyword+"%")
	}
	if category != "" {
		db = db.Where("category = ?", category)
	}

	var total int64
	db.Count(&total)

	var articles []models.Article
	db.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&articles)

	response.SuccessPage(c, articles, total, page, pageSize)
}

// AdminCreateArticle 后台创建资讯
func AdminCreateArticle(c *gin.Context) {
	var article models.Article
	if err := c.ShouldBindJSON(&article); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	userID, _ := c.Get("userID")
	article.AuthorID = userID.(uint)
	if role, ok := c.Get("role"); ok && role.(string) == "operator" {
		article.Status = 2
		article.IsTop = false
	}

	// 当状态为已发布时，设置发布时间
	if article.Status == 1 {
		now := time.Now()
		article.PublishAt = &now
	}

	if err := database.DB.Create(&article).Error; err != nil {
		response.ServerError(c, err)
		return
	}
	response.Success(c, article)
}

// AdminUpdateArticle 后台更新资讯
func AdminUpdateArticle(c *gin.Context) {
	id := c.Param("id")
	var article models.Article
	if err := database.DB.First(&article, id).Error; err != nil {
		response.NotFound(c, "资讯不存在")
		return
	}
	
	// 保存原状态
	oldStatus := article.Status
	
	if err := c.ShouldBindJSON(&article); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if role, ok := c.Get("role"); ok && role.(string) == "operator" {
		article.Status = 2
		article.IsTop = false
	}
	
	// 当状态从非已发布状态变为已发布状态时，设置发布时间
	if article.Status == 1 && oldStatus != 1 {
		now := time.Now()
		article.PublishAt = &now
	}
	database.DB.Save(&article)
	response.Success(c, article)
}

// AdminDeleteArticle 后台删除资讯
func AdminDeleteArticle(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&models.Article{}, id)
	response.SuccessWithMsg(c, "删除成功", nil)
}
