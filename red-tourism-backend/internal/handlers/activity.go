package handlers

import (
	"strconv"

	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/models"
	"red-tourism-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// GetActivities 获取活动列表
func GetActivities(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	keyword := c.Query("keyword")

	db := database.DB.Model(&models.Activity{}).Where("status IN (1,2,3)")
	if keyword != "" {
		db = db.Where("title LIKE ?", "%"+keyword+"%")
	}

	var total int64
	db.Count(&total)

	var activities []models.Activity
	db.Preload("Site").Order("start_at ASC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&activities)

	response.SuccessPage(c, activities, total, page, pageSize)
}

// GetActivityDetail 获取活动详情
func GetActivityDetail(c *gin.Context) {
	id := c.Param("id")
	var activity models.Activity
	if err := database.DB.Preload("Site").Where("status IN (1,2,3)").First(&activity, id).Error; err != nil {
		response.NotFound(c, "活动不存在")
		return
	}

	userID, _ := c.Get("userID")
	isRegistered := false
	if uid, ok := userID.(uint); ok && uid > 0 {
		var reg models.ActivityRegistration
		if database.DB.Where("activity_id = ? AND user_id = ? AND status != 0", activity.ID, uid).First(&reg).Error == nil {
			isRegistered = true
		}
	}

	response.Success(c, gin.H{
		"activity":      activity,
		"is_registered": isRegistered,
	})
}

// RegisterActivity 报名活动
func RegisterActivity(c *gin.Context) {
	activityID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	userID, _ := c.Get("userID")

	var activity models.Activity
	if err := database.DB.First(&activity, activityID).Error; err != nil {
		response.NotFound(c, "活动不存在")
		return
	}

	// 检查是否已报名
	var existing models.ActivityRegistration
	if database.DB.Where("activity_id = ? AND user_id = ? AND status != 0", activityID, userID).First(&existing).Error == nil {
		response.Fail(c, 400, "已报名该活动")
		return
	}

	// 检查名额
	if activity.MaxCount > 0 && activity.RegCount >= activity.MaxCount {
		response.Fail(c, 400, "名额已满")
		return
	}

	var req struct {
		Name  string `json:"name" binding:"required"`
		Phone string `json:"phone" binding:"required"`
		Count int    `json:"count" binding:"min=1"`
		Note  string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if req.Count == 0 {
		req.Count = 1
	}

	reg := models.ActivityRegistration{
		ActivityID: uint(activityID),
		UserID:     userID.(uint),
		Name:       req.Name,
		Phone:      req.Phone,
		Count:      req.Count,
		Note:       req.Note,
		Status:     1,
	}

	tx := database.DB.Begin()
	tx.Create(&reg)
	tx.Model(&models.Activity{}).Where("id = ?", activityID).
		UpdateColumn("reg_count", activity.RegCount+req.Count)
	tx.Commit()

	response.SuccessWithMsg(c, "报名成功", reg)
}

// GetMyRegistrations 获取我的报名列表
func GetMyRegistrations(c *gin.Context) {
	userID, _ := c.Get("userID")
	var regs []models.ActivityRegistration
	database.DB.Where("user_id = ?", userID).
		Preload("Activity").Preload("Activity.Site").
		Order("created_at DESC").Find(&regs)
	response.Success(c, regs)
}

// AdminGetActivities 后台活动列表
func AdminGetActivities(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	var total int64
	database.DB.Model(&models.Activity{}).Count(&total)

	var activities []models.Activity
	database.DB.Preload("Site").Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&activities)

	response.SuccessPage(c, activities, total, page, pageSize)
}

// AdminCreateActivity 后台创建活动
func AdminCreateActivity(c *gin.Context) {
	var activity models.Activity
	if err := c.ShouldBindJSON(&activity); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if role, ok := c.Get("role"); ok && role.(string) == "operator" {
		activity.Status = 4
	}
	database.DB.Create(&activity)
	response.Success(c, activity)
}

// AdminUpdateActivity 后台更新活动
func AdminUpdateActivity(c *gin.Context) {
	id := c.Param("id")
	var activity models.Activity
	if err := database.DB.First(&activity, id).Error; err != nil {
		response.NotFound(c, "活动不存在")
		return
	}
	c.ShouldBindJSON(&activity)
	if role, ok := c.Get("role"); ok && role.(string) == "operator" {
		activity.Status = 4
	}
	database.DB.Save(&activity)
	response.Success(c, activity)
}

// AdminDeleteActivity 后台删除活动
func AdminDeleteActivity(c *gin.Context) {
	id := c.Param("id")
	var activity models.Activity
	if err := database.DB.First(&activity, id).Error; err != nil {
		response.NotFound(c, "活动不存在")
		return
	}
	database.DB.Delete(&activity)
	response.SuccessWithMsg(c, "删除成功", nil)
}

// AdminGetRegistrations 后台获取报名列表
func AdminGetRegistrations(c *gin.Context) {
	activityID := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var total int64
	database.DB.Model(&models.ActivityRegistration{}).Where("activity_id = ?", activityID).Count(&total)

	var regs []models.ActivityRegistration
	database.DB.Where("activity_id = ?", activityID).
		Preload("User").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&regs)

	response.SuccessPage(c, regs, total, page, pageSize)
}
