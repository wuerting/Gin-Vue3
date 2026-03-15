package handlers

import (
	"strconv"

	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/middleware"
	"red-tourism-backend/internal/models"
	"red-tourism-backend/pkg/response"
	"red-tourism-backend/pkg/upload"

	"github.com/gin-gonic/gin"
)

// GetSites 获取基地列表
func GetSites(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "12"))
	keyword := c.Query("keyword")
	districtID := c.Query("district_id")
	categoryID := c.Query("category_id")
	isBooking := c.Query("is_booking")
	sortBy := c.DefaultQuery("sort", "view_count") // view_count | avg_rating | created_at

	db := database.DB.Model(&models.Site{}).Where("status = 1")

	if keyword != "" {
		db = db.Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if districtID != "" {
		db = db.Where("district_id = ?", districtID)
	}
	if categoryID != "" {
		db = db.Where("category_id = ?", categoryID)
	}
	if isBooking == "1" {
		db = db.Where("is_booking = true")
	}

	var total int64
	db.Count(&total)

	var sites []models.Site
	offset := (page - 1) * pageSize
	db.Preload("District").Preload("Category").
		Order(sortBy + " DESC").
		Offset(offset).Limit(pageSize).
		Find(&sites)

	response.SuccessPage(c, sites, total, page, pageSize)
}

// GetSiteDetail 获取基地详情
func GetSiteDetail(c *gin.Context) {
	id := c.Param("id")
	var site models.Site
	if err := database.DB.Preload("District").Preload("Category").
		Preload("Images").Preload("Tags").
		First(&site, id).Error; err != nil {
		response.NotFound(c, "基地不存在")
		return
	}

	// 增加浏览量
	database.DB.Model(&site).UpdateColumn("view_count", site.ViewCount+1)
	// 重新获取更新后的值
	database.DB.Preload("District").Preload("Category").Preload("Images").Preload("Tags").First(&site, id)

	// 当前用户是否收藏
	userID := middleware.GetCurrentUserID(c)
	isFavored := false
	if userID > 0 {
		var fav models.Favorite
		if database.DB.Where("user_id = ? AND target_id = ? AND target_type = 'site'", userID, site.ID).First(&fav).Error == nil {
			isFavored = true
		}
	}

	// 获取周边基地（同区县、同分类）
	var nearby []models.Site
	database.DB.Where("district_id = ? AND id != ? AND status = 1", site.DistrictID, site.ID).
		Preload("District").Limit(6).Find(&nearby)

	response.Success(c, gin.H{
		"site":       site,
		"is_favored": isFavored,
		"nearby":     nearby,
	})
}

// GetMapSites 获取地图上的所有基地点位
func GetMapSites(c *gin.Context) {
	categoryID := c.Query("category_id")
	db := database.DB.Model(&models.Site{}).Where("status = 1")
	if categoryID != "" {
		db = db.Where("category_id = ?", categoryID)
	}

	var rows []models.Site
	db.Preload("District").Find(&rows)

	// 若基地未配置经纬度，则降级使用所属区县中心点坐标
	sites := make([]struct {
		ID         uint    `json:"id"`
		Name       string  `json:"name"`
		Cover      string  `json:"cover"`
		Longitude  float64 `json:"longitude"`
		Latitude   float64 `json:"latitude"`
		CategoryID uint    `json:"category_id"`
		AvgRating  float64 `json:"avg_rating"`
	}, 0, len(rows))

	for _, s := range rows {
		lng := s.Longitude
		lat := s.Latitude
		if (lng == 0 || lat == 0) && s.District != nil {
			lng = s.District.Longitude
			lat = s.District.Latitude
		}
		if lng == 0 || lat == 0 {
			continue
		}
		sites = append(sites, struct {
			ID         uint    `json:"id"`
			Name       string  `json:"name"`
			Cover      string  `json:"cover"`
			Longitude  float64 `json:"longitude"`
			Latitude   float64 `json:"latitude"`
			CategoryID uint    `json:"category_id"`
			AvgRating  float64 `json:"avg_rating"`
		}{
			ID:         s.ID,
			Name:       s.Name,
			Cover:      s.Cover,
			Longitude:  lng,
			Latitude:   lat,
			CategoryID: s.CategoryID,
			AvgRating:  s.AvgRating,
		})
	}
	response.Success(c, sites)
}

// GetRecommendSites 获取推荐基地（首页）
func GetRecommendSites(c *gin.Context) {
	var sites []models.Site
	database.DB.Where("status = 1 AND is_top = true").
		Preload("District").Preload("Category").
		Order("view_count DESC").Limit(8).Find(&sites)
	response.Success(c, sites)
}

// ============ 后台管理 ============

// AdminGetSites 后台基地列表
func AdminGetSites(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	keyword := c.Query("keyword")
	status := c.Query("status")

	db := database.DB.Model(&models.Site{})
	if keyword != "" {
		db = db.Where("name LIKE ?", "%"+keyword+"%")
	}
	if status != "" {
		db = db.Where("status = ?", status)
	}

	var total int64
	db.Count(&total)

	var sites []models.Site
	db.Preload("District").Preload("Category").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&sites)

	response.SuccessPage(c, sites, total, page, pageSize)
}

// AdminCreateSite 后台创建基地
func AdminCreateSite(c *gin.Context) {
	var site models.Site
	if err := c.ShouldBindJSON(&site); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if role, ok := c.Get("role"); ok && role.(string) == "operator" {
		// 运营人员提交内容默认进入待审核
		site.Status = 2
	}
	if err := database.DB.Create(&site).Error; err != nil {
		response.ServerError(c, err)
		return
	}
	response.Success(c, site)
}

// AdminUpdateSite 后台更新基地
func AdminUpdateSite(c *gin.Context) {
	id := c.Param("id")
	var site models.Site
	if err := database.DB.First(&site, id).Error; err != nil {
		response.NotFound(c, "基地不存在")
		return
	}

	if err := c.ShouldBindJSON(&site); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if role, ok := c.Get("role"); ok && role.(string) == "operator" {
		// 运营人员修改后重新进入待审核
		site.Status = 2
	}

	if err := database.DB.Save(&site).Error; err != nil {
		response.ServerError(c, err)
		return
	}
	response.Success(c, site)
}

// AdminDeleteSite 后台删除基地（软删除）
func AdminDeleteSite(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.Site{}, id).Error; err != nil {
		response.ServerError(c, err)
		return
	}
	response.SuccessWithMsg(c, "删除成功", nil)
}

// AdminUpdateSiteStatus 更新基地状态
func AdminUpdateSiteStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status int `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	// 运营人员不能直接上架/下架，只能提交为待审核
	if role, ok := c.Get("role"); ok && role.(string) == "operator" && req.Status != 2 {
		response.Fail(c, 403, "运营人员无权直接上架/下架，请提交审核")
		return
	}
	database.DB.Model(&models.Site{}).Where("id = ?", id).Update("status", req.Status)
	response.SuccessWithMsg(c, "更新成功", nil)
}

// AdminUploadSiteImage 上传基地图片
func AdminUploadSiteImage(c *gin.Context) {
	siteID := c.Param("id")
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请上传文件")
		return
	}

	url, err := upload.SaveFile(file)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}

	// 保存图片记录
	img := models.SiteImage{URL: url, Type: "image"}
	if id, e := strconv.ParseUint(siteID, 10, 32); e == nil {
		img.SiteID = uint(id)
		database.DB.Create(&img)
	}

	response.Success(c, gin.H{"url": url})
}
