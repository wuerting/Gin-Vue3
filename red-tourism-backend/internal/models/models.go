package models

import (
	"time"

	"gorm.io/gorm"
)

// ==================== 基础模型 ====================

type BaseModel struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// ==================== 用户 ====================

type User struct {
	BaseModel
	Username  string     `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Password  string     `json:"-" gorm:"not null"`
	Nickname  string     `json:"nickname" gorm:"size:50"`
	Email     string     `json:"email" gorm:"uniqueIndex;size:100"`
	Phone     string     `json:"phone" gorm:"size:20"`
	Avatar    string     `json:"avatar" gorm:"size:255"`
	Role      string     `json:"role" gorm:"size:20;default:'user'"` // user | operator | admin
	Status    int        `json:"status" gorm:"default:1"`            // 1=正常 0=禁用
	LastLogin *time.Time `json:"last_login"`
}

// ==================== 区县 ====================

type District struct {
	BaseModel
	Name      string  `json:"name" gorm:"uniqueIndex;size:50;not null"`
	Code      string  `json:"code" gorm:"uniqueIndex;size:20"`
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
	Sort      int     `json:"sort" gorm:"default:0"`
}

// ==================== 分类 ====================

type Category struct {
	BaseModel
	Name  string `json:"name" gorm:"uniqueIndex;size:50;not null"`
	Icon  string `json:"icon" gorm:"size:255"`
	Color string `json:"color" gorm:"size:20"`
	Sort  int    `json:"sort" gorm:"default:0"`
}

// ==================== 标签 ====================

type Tag struct {
	BaseModel
	Name  string `json:"name" gorm:"uniqueIndex;size:50;not null"`
	Color string `json:"color" gorm:"size:20"`
}

// ==================== 红色旅游基地 ====================

type Site struct {
	BaseModel
	Name         string  `json:"name" gorm:"size:100;not null;index"`
	Subtitle     string  `json:"subtitle" gorm:"size:200"`
	Description  string  `json:"description" gorm:"type:text"`
	History      string  `json:"history" gorm:"type:longtext"` // 历史背景
	Cover        string  `json:"cover" gorm:"size:255"`
	PanoramaURL  string  `json:"panorama_url" gorm:"size:500"` // 360°全景图URL
	VideoURL     string  `json:"video_url" gorm:"size:500"`    // 宣传视频URL
	DistrictID   uint    `json:"district_id" gorm:"index"`
	CategoryID   uint    `json:"category_id" gorm:"index"`
	Address      string  `json:"address" gorm:"size:255"`
	Longitude    float64 `json:"longitude"`
	Latitude     float64 `json:"latitude"`
	Phone        string  `json:"phone" gorm:"size:50"`
	OpenTime     string  `json:"open_time" gorm:"size:200"`       // 开放时间
	TicketInfo   string  `json:"ticket_info" gorm:"size:500"`     // 票价说明
	Transport    string  `json:"transport" gorm:"type:text"`      // 交通说明
	IsBooking    bool    `json:"is_booking" gorm:"default:false"` // 是否需要预约
	Status       int     `json:"status" gorm:"default:1;index"`   // 1=上架 0=下架 2=待审核
	ViewCount    int64   `json:"view_count" gorm:"default:0"`
	FavorCount   int64   `json:"favor_count" gorm:"default:0"`
	CommentCount int64   `json:"comment_count" gorm:"default:0"`
	AvgRating    float64 `json:"avg_rating" gorm:"default:0"`
	IsTop        bool    `json:"is_top" gorm:"default:false"` // 是否推荐

	// 关联
	District *District   `json:"district,omitempty" gorm:"foreignKey:DistrictID"`
	Category *Category   `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Images   []SiteImage `json:"images,omitempty" gorm:"foreignKey:SiteID"`
	Tags     []Tag       `json:"tags,omitempty" gorm:"many2many:site_tags;"`
}

type SiteImage struct {
	BaseModel
	SiteID uint   `json:"site_id" gorm:"index;not null"`
	URL    string `json:"url" gorm:"size:255;not null"`
	Type   string `json:"type" gorm:"size:20;default:'image'"` // image | video
	Sort   int    `json:"sort" gorm:"default:0"`
}

type SiteTag struct {
	SiteID uint `gorm:"primaryKey"`
	TagID  uint `gorm:"primaryKey"`
}

// ==================== 路线 ====================

type Route struct {
	BaseModel
	Name         string  `json:"name" gorm:"size:100;not null;index"`
	Description  string  `json:"description" gorm:"type:text"`
	Cover        string  `json:"cover" gorm:"size:255"`
	Days         int     `json:"days" gorm:"default:1"`    // 天数
	Theme        string  `json:"theme" gorm:"size:50"`     // 主题：经典/研学/亲子/红色
	Transport    string  `json:"transport" gorm:"size:50"` // 建议交通方式
	EstimateKm   float64 `json:"estimate_km"`              // 预计里程
	EstimateHour float64 `json:"estimate_hour"`            // 预计时长
	ViewCount    int64   `json:"view_count" gorm:"default:0"`
	Status       int     `json:"status" gorm:"default:1"`

	// 关联
	Sites []RouteSite `json:"sites,omitempty" gorm:"foreignKey:RouteID"`
}

type RouteSite struct {
	ID       uint    `json:"id" gorm:"primaryKey;autoIncrement"`
	RouteID  uint    `json:"route_id" gorm:"index;not null"`
	SiteID   uint    `json:"site_id" gorm:"not null"`
	Sort     int     `json:"sort" gorm:"default:0"`
	Note     string  `json:"note" gorm:"size:500"` // 游览说明
	StayHour float64 `json:"stay_hour"`            // 建议停留时长

	Site *Site `json:"site,omitempty" gorm:"foreignKey:SiteID"`
}

// ==================== 资讯 ====================

type Article struct {
	BaseModel
	Title     string     `json:"title" gorm:"size:200;not null;index"`
	Summary   string     `json:"summary" gorm:"size:500"`
	Content   string     `json:"content" gorm:"type:longtext"`
	Cover     string     `json:"cover" gorm:"size:255"`
	Category  string     `json:"category" gorm:"size:50"` // news | guide | notice | dynamic
	AuthorID  uint       `json:"author_id"`
	IsTop     bool       `json:"is_top" gorm:"default:false"`
	Status    int        `json:"status" gorm:"default:1"` // 1=发布 0=草稿
	ViewCount int64      `json:"view_count" gorm:"default:0"`
	PublishAt *time.Time `json:"publish_at"`

	Author *User `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
}

// ==================== 活动 ====================

type Activity struct {
	BaseModel
	Title       string     `json:"title" gorm:"size:200;not null;index"`
	Description string     `json:"description" gorm:"type:text"`
	Cover       string     `json:"cover" gorm:"size:255"`
	SiteID      uint       `json:"site_id"`
	StartAt     time.Time  `json:"start_at"`
	EndAt       time.Time  `json:"end_at"`
	RegDeadline *time.Time `json:"reg_deadline"`
	MaxCount    int        `json:"max_count" gorm:"default:0"` // 0=不限
	RegCount    int        `json:"reg_count" gorm:"default:0"`
	IsBooking   bool       `json:"is_booking" gorm:"default:false"`
	Status      int        `json:"status" gorm:"default:1"` // 1=报名中 2=进行中 3=已结束 4=待审核 0=下架
	Notice      string     `json:"notice" gorm:"type:text"` // 注意事项

	Site *Site `json:"site,omitempty" gorm:"foreignKey:SiteID"`
}

type ActivityRegistration struct {
	BaseModel
	ActivityID uint   `json:"activity_id" gorm:"index;not null"`
	UserID     uint   `json:"user_id" gorm:"index;not null"`
	Name       string `json:"name" gorm:"size:50"`
	Phone      string `json:"phone" gorm:"size:20"`
	Count      int    `json:"count" gorm:"default:1"`  // 人数
	Status     int    `json:"status" gorm:"default:1"` // 1=已报名 2=已签到 0=已取消
	Note       string `json:"note" gorm:"size:500"`

	Activity *Activity `json:"activity,omitempty" gorm:"foreignKey:ActivityID"`
	User     *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// ==================== 评论 ====================

type Comment struct {
	BaseModel
	UserID     uint   `json:"user_id" gorm:"index;not null"`
	TargetID   uint   `json:"target_id" gorm:"index;not null"`
	TargetType string `json:"target_type" gorm:"size:20"` // site | article | activity
	Content    string `json:"content" gorm:"type:text;not null"`
	Rating     int    `json:"rating" gorm:"default:5"` // 1-5 仅对基地有效
	Status     int    `json:"status" gorm:"default:1"` // 1=显示 0=隐藏（审核）
	LikeCount  int    `json:"like_count" gorm:"default:0"`

	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// ==================== 收藏 ====================

type Favorite struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID     uint      `json:"user_id" gorm:"index;not null"`
	TargetID   uint      `json:"target_id" gorm:"not null"`
	TargetType string    `json:"target_type" gorm:"size:20"` // site | route | article
	CreatedAt  time.Time `json:"created_at"`
}

// ==================== 行程 ====================

type Itinerary struct {
	BaseModel
	UserID      uint   `json:"user_id" gorm:"index;not null"`
	Name        string `json:"name" gorm:"size:100;not null"`
	Description string `json:"description" gorm:"size:500"`
	Days        int    `json:"days" gorm:"default:1"`
	IsPublic    bool   `json:"is_public" gorm:"default:false"`

	User  *User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Sites []ItinerarySite `json:"sites,omitempty" gorm:"foreignKey:ItineraryID"`
}

type ItinerarySite struct {
	ID          uint    `json:"id" gorm:"primaryKey;autoIncrement"`
	ItineraryID uint    `json:"itinerary_id" gorm:"index;not null"`
	SiteID      uint    `json:"site_id" gorm:"not null"`
	Day         int     `json:"day" gorm:"default:1"`
	Sort        int     `json:"sort" gorm:"default:0"`
	Note        string  `json:"note" gorm:"size:500"`
	StayHour    float64 `json:"stay_hour"`

	Site *Site `json:"site,omitempty" gorm:"foreignKey:SiteID"`
}

// ==================== Banner ====================

type Banner struct {
	BaseModel
	Title    string `json:"title" gorm:"size:100"`
	Image    string `json:"image" gorm:"size:255;not null"`
	Link     string `json:"link" gorm:"size:255"`
	LinkType string `json:"link_type" gorm:"size:20"` // site | route | article | url
	LinkID   uint   `json:"link_id"`
	Sort     int    `json:"sort" gorm:"default:0"`
	Status   int    `json:"status" gorm:"default:1"`
}

// ==================== 操作日志 ====================

type OperationLog struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID     uint      `json:"user_id" gorm:"index"`
	Username   string    `json:"username" gorm:"size:50"`
	Method     string    `json:"method" gorm:"size:10"`
	Path       string    `json:"path" gorm:"size:255"`
	Action     string    `json:"action" gorm:"size:100"`
	Module     string    `json:"module" gorm:"size:50"`
	TargetID   uint      `json:"target_id"`
	IP         string    `json:"ip" gorm:"size:50"`
	UserAgent  string    `json:"user_agent" gorm:"size:500"`
	Status     int       `json:"status"` // 1=成功 0=失败
	StatusCode int       `json:"status_code" gorm:"default:200"`
	Latency    int64     `json:"latency" gorm:"default:0"` // ms
	CreatedAt  time.Time `json:"created_at"`
}
