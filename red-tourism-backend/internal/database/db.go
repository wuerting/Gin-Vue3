package database

import (
	"fmt"
	"log"
	"time"

	"red-tourism-backend/config"
	"red-tourism-backend/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init() {
	cfg := config.GlobalConfig.Database
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName, cfg.Charset)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("获取底层 DB 失败: %v", err)
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 自动迁移
	autoMigrate()
	log.Println("数据库初始化成功")
}

func autoMigrate() {
	err := DB.AutoMigrate(
		&models.User{},
		&models.District{},
		&models.Category{},
		&models.Tag{},
		&models.Site{},
		&models.SiteImage{},
		&models.SiteTag{},
		&models.Route{},
		&models.RouteSite{},
		&models.Article{},
		&models.Activity{},
		&models.ActivityRegistration{},
		&models.Comment{},
		&models.Favorite{},
		&models.Itinerary{},
		&models.ItinerarySite{},
		&models.Banner{},
		&models.OperationLog{},
	)
	if err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
}
