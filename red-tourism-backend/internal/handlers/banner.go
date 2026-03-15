package handlers

import (
	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/models"
	"red-tourism-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// GetBanners 获取Banner列表（前台）
func GetBanners(c *gin.Context) {
	var banners []models.Banner
	database.DB.Where("status = 1").Order("sort ASC").Find(&banners)
	response.Success(c, banners)
}

// AdminGetBanners 后台Banner管理
func AdminGetBanners(c *gin.Context) {
	var banners []models.Banner
	database.DB.Order("sort ASC").Find(&banners)
	response.Success(c, banners)
}

// AdminCreateBanner 创建Banner
func AdminCreateBanner(c *gin.Context) {
	var banner models.Banner
	if err := c.ShouldBindJSON(&banner); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	database.DB.Create(&banner)
	response.Success(c, banner)
}

// AdminUpdateBanner 更新Banner
func AdminUpdateBanner(c *gin.Context) {
	id := c.Param("id")
	var banner models.Banner
	if err := database.DB.First(&banner, id).Error; err != nil {
		response.NotFound(c, "Banner不存在")
		return
	}
	c.ShouldBindJSON(&banner)
	database.DB.Save(&banner)
	response.Success(c, banner)
}

// AdminDeleteBanner 删除Banner
func AdminDeleteBanner(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&models.Banner{}, id)
	response.SuccessWithMsg(c, "删除成功", nil)
}
