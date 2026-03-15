package handlers

import (
	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/models"
	"red-tourism-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ToggleFavorite 收藏/取消收藏
func ToggleFavorite(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req struct {
		TargetID   uint   `json:"target_id" binding:"required"`
		TargetType string `json:"target_type" binding:"required"` // site | route | article
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	var fav models.Favorite
	err := database.DB.Where("user_id = ? AND target_id = ? AND target_type = ?",
		userID, req.TargetID, req.TargetType).First(&fav).Error

	if err == nil {
		// 已收藏，取消
		database.DB.Delete(&fav)
		// 更新收藏数
		if req.TargetType == "site" {
			database.DB.Model(&models.Site{}).Where("id = ?", req.TargetID).
				UpdateColumn("favor_count", gorm.Expr("favor_count - 1"))
		}
		response.SuccessWithMsg(c, "已取消收藏", gin.H{"is_favored": false})
	} else {
		// 未收藏，添加
		fav = models.Favorite{
			UserID:     userID.(uint),
			TargetID:   req.TargetID,
			TargetType: req.TargetType,
		}
		database.DB.Create(&fav)
		if req.TargetType == "site" {
			database.DB.Model(&models.Site{}).Where("id = ?", req.TargetID).
				UpdateColumn("favor_count", gorm.Expr("favor_count + 1"))
		}
		response.SuccessWithMsg(c, "收藏成功", gin.H{"is_favored": true})
	}
}

// GetMyFavorites 获取我的收藏
func GetMyFavorites(c *gin.Context) {
	userID, _ := c.Get("userID")
	targetType := c.DefaultQuery("type", "site")

	var favs []models.Favorite
	database.DB.Where("user_id = ? AND target_type = ?", userID, targetType).
		Order("created_at DESC").Find(&favs)

	// 根据类型获取详情
	var result []interface{}
	for _, fav := range favs {
		switch targetType {
		case "site":
			var site models.Site
			if database.DB.Preload("District").Preload("Category").First(&site, fav.TargetID).Error == nil {
				result = append(result, site)
			}
		case "route":
			var route models.Route
			if database.DB.First(&route, fav.TargetID).Error == nil {
				result = append(result, route)
			}
		case "article":
			var article models.Article
			if database.DB.First(&article, fav.TargetID).Error == nil {
				result = append(result, article)
			}
		}
	}

	response.Success(c, result)
}
