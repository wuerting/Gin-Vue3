package handlers

import (
	"strconv"

	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/models"
	"red-tourism-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetMyItineraries 获取我的行程
func GetMyItineraries(c *gin.Context) {
	userID, _ := c.Get("userID")
	var itineraries []models.Itinerary
	database.DB.Where("user_id = ?", userID).
		Preload("Sites", func(db *gorm.DB) *gorm.DB {
			return db.Order("day ASC, sort ASC")
		}).
		Preload("Sites.Site").
		Order("created_at DESC").Find(&itineraries)
	response.Success(c, itineraries)
}

// CreateItinerary 创建行程
func CreateItinerary(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		Days        int    `json:"days"`
		IsPublic    bool   `json:"is_public"`
		Sites       []struct {
			SiteID   uint    `json:"site_id"`
			Day      int     `json:"day"`
			Sort     int     `json:"sort"`
			Note     string  `json:"note"`
			StayHour float64 `json:"stay_hour"`
		} `json:"sites"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	itinerary := models.Itinerary{
		UserID:      userID.(uint),
		Name:        req.Name,
		Description: req.Description,
		Days:        req.Days,
		IsPublic:    req.IsPublic,
	}

	tx := database.DB.Begin()
	tx.Create(&itinerary)

	for _, s := range req.Sites {
		is := models.ItinerarySite{
			ItineraryID: itinerary.ID,
			SiteID:      s.SiteID,
			Day:         s.Day,
			Sort:        s.Sort,
			Note:        s.Note,
			StayHour:    s.StayHour,
		}
		tx.Create(&is)
	}
	tx.Commit()

	response.Success(c, itinerary)
}

// UpdateItinerary 更新行程
func UpdateItinerary(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	var itinerary models.Itinerary
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&itinerary).Error; err != nil {
		response.NotFound(c, "行程不存在")
		return
	}

	c.ShouldBindJSON(&itinerary)
	database.DB.Save(&itinerary)
	response.Success(c, itinerary)
}

// DeleteItinerary 删除行程
func DeleteItinerary(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	result := database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Itinerary{})
	if result.RowsAffected == 0 {
		response.NotFound(c, "行程不存在")
		return
	}
	response.SuccessWithMsg(c, "删除成功", nil)
}

// AddItinerarySite 添加景点到行程
func AddItinerarySite(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	userID, _ := c.Get("userID")

	var itinerary models.Itinerary
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&itinerary).Error; err != nil {
		response.NotFound(c, "行程不存在")
		return
	}

	var req struct {
		SiteID   uint    `json:"site_id" binding:"required"`
		Day      int     `json:"day"`
		Sort     int     `json:"sort"`
		Note     string  `json:"note"`
		StayHour float64 `json:"stay_hour"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	is := models.ItinerarySite{
		ItineraryID: uint(id),
		SiteID:      req.SiteID,
		Day:         req.Day,
		Sort:        req.Sort,
		Note:        req.Note,
		StayHour:    req.StayHour,
	}
	database.DB.Create(&is)
	response.Success(c, is)
}
