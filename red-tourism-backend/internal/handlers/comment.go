package handlers

import (
	"strconv"

	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/models"
	"red-tourism-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetComments 获取评论列表
func GetComments(c *gin.Context) {
	targetID := c.Query("target_id")
	targetType := c.DefaultQuery("target_type", "site")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if targetID == "" {
		response.SuccessPage(c, []models.Comment{}, 0, page, pageSize)
		return
	}

	var total int64
	database.DB.Model(&models.Comment{}).
		Where("target_id = ? AND target_type = ? AND status = 1", targetID, targetType).
		Count(&total)

	var comments []models.Comment
	database.DB.Where("target_id = ? AND target_type = ? AND status = 1", targetID, targetType).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, nickname, avatar")
		}).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&comments)

	response.SuccessPage(c, comments, total, page, pageSize)
}

// GetMyComments 获取当前用户评论
func GetMyComments(c *gin.Context) {
	userID, _ := c.Get("userID")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	var total int64
	database.DB.Model(&models.Comment{}).
		Where("user_id = ?", userID).
		Count(&total)

	var comments []models.Comment
	database.DB.Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&comments)

	response.SuccessPage(c, comments, total, page, pageSize)
}

// CreateComment 发表评论
func CreateComment(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req struct {
		TargetID   uint   `json:"target_id" binding:"required"`
		TargetType string `json:"target_type" binding:"required"`
		Content    string `json:"content" binding:"required,min=5,max=500"`
		Rating     int    `json:"rating"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if req.Rating < 1 || req.Rating > 5 {
		req.Rating = 5
	}

	comment := models.Comment{
		UserID:     userID.(uint),
		TargetID:   req.TargetID,
		TargetType: req.TargetType,
		Content:    req.Content,
		Rating:     req.Rating,
		Status:     1,
	}
	if err := database.DB.Create(&comment).Error; err != nil {
		response.ServerError(c, err)
		return
	}

	// 更新基地评分和评论数
	if req.TargetType == "site" {
		var result struct {
			AvgRating    float64
			CommentCount int64
		}
		database.DB.Model(&models.Comment{}).
			Select("AVG(rating) as avg_rating, COUNT(*) as comment_count").
			Where("target_id = ? AND target_type = 'site' AND status = 1", req.TargetID).
			Scan(&result)
		database.DB.Model(&models.Site{}).Where("id = ?", req.TargetID).
			Updates(map[string]interface{}{
				"avg_rating":    result.AvgRating,
				"comment_count": result.CommentCount,
			})
	}

	// 加载用户信息
	database.DB.Preload("User").First(&comment, comment.ID)
	response.Success(c, comment)
}

// DeleteComment 删除评论（本人或管理员）
func DeleteComment(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")
	role, _ := c.Get("role")

	var comment models.Comment
	if err := database.DB.First(&comment, id).Error; err != nil {
		response.NotFound(c, "评论不存在")
		return
	}

	if comment.UserID != userID.(uint) && role.(string) != "admin" {
		response.Forbidden(c)
		return
	}

	database.DB.Delete(&comment)
	response.SuccessWithMsg(c, "删除成功", nil)
}

// AdminGetComments 后台评论列表
func AdminGetComments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")

	db := database.DB.Model(&models.Comment{})
	if status != "" {
		db = db.Where("status = ?", status)
	}

	var total int64
	db.Count(&total)

	var comments []models.Comment
	db.Preload("User").Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&comments)

	response.SuccessPage(c, comments, total, page, pageSize)
}

// AdminUpdateCommentStatus 审核评论
func AdminUpdateCommentStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status int `json:"status"`
	}
	c.ShouldBindJSON(&req)
	database.DB.Model(&models.Comment{}).Where("id = ?", id).Update("status", req.Status)
	response.SuccessWithMsg(c, "操作成功", nil)
}
