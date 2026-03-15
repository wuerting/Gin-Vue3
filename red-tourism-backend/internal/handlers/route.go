package handlers

import (
	"strconv"

	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/models"
	"red-tourism-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetRoutes 获取路线列表
func GetRoutes(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	keyword := c.Query("keyword")
	theme := c.Query("theme")
	days := c.Query("days")

	db := database.DB.Model(&models.Route{}).Where("status = 1")
	if keyword != "" {
		db = db.Where("name LIKE ?", "%"+keyword+"%")
	}
	if theme != "" {
		db = db.Where("theme = ?", theme)
	}
	if days != "" {
		db = db.Where("days = ?", days)
	}

	var total int64
	db.Count(&total)

	var routes []models.Route
	db.Order("view_count DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&routes)

	response.SuccessPage(c, routes, total, page, pageSize)
}

// GetRouteDetail 获取路线详情
func GetRouteDetail(c *gin.Context) {
	id := c.Param("id")
	var route models.Route
	if err := database.DB.
		Preload("Sites", func(db *gorm.DB) *gorm.DB {
			return db.Order("route_sites.sort ASC")
		}).
		Preload("Sites.Site").
		Preload("Sites.Site.District").
		First(&route, id).Error; err != nil {
		response.NotFound(c, "路线不存在")
		return
	}

	database.DB.Model(&route).UpdateColumn("view_count", route.ViewCount+1)
	response.Success(c, route)
}

// AdminGetRoutes 后台路线列表
func AdminGetRoutes(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	var total int64
	database.DB.Model(&models.Route{}).Count(&total)

	var routes []models.Route
	database.DB.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&routes)

	response.SuccessPage(c, routes, total, page, pageSize)
}

// AdminCreateRoute 后台创建路线
func AdminCreateRoute(c *gin.Context) {
	var req struct {
		models.Route
		SiteIDs []struct {
			SiteID   uint    `json:"site_id"`
			Sort     int     `json:"sort"`
			Note     string  `json:"note"`
			StayHour float64 `json:"stay_hour"`
		} `json:"site_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if role, ok := c.Get("role"); ok && role.(string) == "operator" {
		req.Route.Status = 2
	}

	tx := database.DB.Begin()
	if err := tx.Create(&req.Route).Error; err != nil {
		tx.Rollback()
		response.ServerError(c, err)
		return
	}

	for _, s := range req.SiteIDs {
		rs := models.RouteSite{
			RouteID:  req.Route.ID,
			SiteID:   s.SiteID,
			Sort:     s.Sort,
			Note:     s.Note,
			StayHour: s.StayHour,
		}
		tx.Create(&rs)
	}
	tx.Commit()
	response.Success(c, req.Route)
}

// AdminUpdateRoute 后台更新路线
func AdminUpdateRoute(c *gin.Context) {
	id := c.Param("id")
	var route models.Route
	if err := database.DB.First(&route, id).Error; err != nil {
		response.NotFound(c, "路线不存在")
		return
	}
	if err := c.ShouldBindJSON(&route); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if role, ok := c.Get("role"); ok && role.(string) == "operator" {
		route.Status = 2
	}
	database.DB.Save(&route)
	response.Success(c, route)
}

// AdminDeleteRoute 后台删除路线
func AdminDeleteRoute(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&models.Route{}, id)
	response.SuccessWithMsg(c, "删除成功", nil)
}
