package main

import (
	"flag"
	"log"

	"red-tourism-backend/config"
	"red-tourism-backend/internal/cache"
	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/router"
)

// @title 遵义市红色旅游基地推广平台 API
// @version 1.0
// @description 基于 Gin+Vue 的遵义市红色旅游基地推广平台后端接口
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	configPath := flag.String("config", "./config/config.yaml", "配置文件路径")
	flag.Parse()

	// 初始化配置
	config.Init(*configPath)

	// 初始化数据库
	database.Init()

	// 初始化 Redis
	cache.Init()

	// 初始化路由并启动
	r := router.Setup()

	log.Printf("服务启动成功，监听端口 %d", config.GlobalConfig.Server.Port)
	router.Run(r)
}
