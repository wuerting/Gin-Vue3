package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"red-tourism-backend/config"

	"github.com/redis/go-redis/v9"
)

var Rdb *redis.Client
var ctx = context.Background()

// Init 初始化 Redis 连接
func Init() {
	cfg := config.GlobalConfig.Redis
	Rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// 测试连接
	if err := Rdb.Ping(ctx).Err(); err != nil {
		fmt.Printf("Redis 连接失败: %v\n", err)
		return
	}
	fmt.Println("Redis 连接成功")
}

// Set 设置缓存
func Set(key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return Rdb.Set(ctx, key, data, expiration).Err()
}

// Get 获取缓存
func Get(key string, dest interface{}) error {
	data, err := Rdb.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// Delete 删除缓存
func Delete(key string) error {
	return Rdb.Del(ctx, key).Err()
}

// DeletePattern 按模式删除缓存
func DeletePattern(pattern string) error {
	keys, err := Rdb.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return Rdb.Del(ctx, keys...).Err()
	}
	return nil
}

// Exists 检查 key 是否存在
func Exists(key string) bool {
	n, err := Rdb.Exists(ctx, key).Result()
	if err != nil {
		return false
	}
	return n > 0
}

// Incr 自增
func Incr(key string) (int64, error) {
	return Rdb.Incr(ctx, key).Result()
}

// Expire 设置过期时间
func Expire(key string, expiration time.Duration) error {
	return Rdb.Expire(ctx, key, expiration).Err()
}

// ==================== 常用缓存 Key 生成 ====================

// KeySiteDetail 基地详情缓存
func KeySiteDetail(siteID uint) string {
	return fmt.Sprintf("site:detail:%d", siteID)
}

// KeySiteList 基地列表缓存
func KeySiteList(params string) string {
	return fmt.Sprintf("site:list:%s", params)
}

// KeyRouteDetail 路线详情缓存
func KeyRouteDetail(routeID uint) string {
	return fmt.Sprintf("route:detail:%d", routeID)
}

// KeyArticleDetail 资讯详情缓存
func KeyArticleDetail(articleID uint) string {
	return fmt.Sprintf("article:detail:%d", articleID)
}

// KeyActivityDetail 活动详情缓存
func KeyActivityDetail(activityID uint) string {
	return fmt.Sprintf("activity:detail:%d", activityID)
}

// KeyUserFavorites 用户收藏缓存
func KeyUserFavorites(userID uint) string {
	return fmt.Sprintf("user:%d:favorites", userID)
}

// KeyViewCount 浏览量缓存
func KeyViewCount(targetType string, targetID uint) string {
	return fmt.Sprintf("viewcount:%s:%d", targetType, targetID)
}

// KeyHotSites 热门基地缓存
func KeyHotSites() string {
	return "hot:sites"
}

// KeyHotRoutes 热门路线缓存
func KeyHotRoutes() string {
	return "hot:routes"
}

// KeyBanners Banner 缓存
func KeyBanners() string {
	return "banners"
}

// KeyDistricts 区县缓存
func KeyDistricts() string {
	return "districts"
}

// KeyCategories 分类缓存
func KeyCategories() string {
	return "categories"
}

// KeyDashboard 数据看板缓存
func KeyDashboard() string {
	return "admin:dashboard"
}
