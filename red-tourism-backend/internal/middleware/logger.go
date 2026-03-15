package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"red-tourism-backend/internal/database"
	"red-tourism-backend/internal/models"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// OperationLog 记录操作日志
func OperationLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 跳过预检请求
		method := c.Request.Method
		if method == "OPTIONS" {
			c.Next()
			return
		}

		// 获取用户信息
		userID, _ := c.Get("userID")
		username, _ := c.Get("username")

		// 读取请求体
		var requestBody string
		if c.Request.Body != nil {
			bodyBytes, _ := io.ReadAll(c.Request.Body)
			requestBody = string(bodyBytes)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		// 记录开始时间
		start := time.Now()

		// 执行请求
		c.Next()

		// 计算执行时间
		latency := time.Since(start)

		// 获取响应状态
		status := c.Writer.Status()
		statusVal := 1
		if status >= 400 {
			statusVal = 0
		}

		// 解析操作模块和动作
		module, action := parseOperation(c.Request.URL.Path, method)

		// 创建日志记录
		log := models.OperationLog{
			UserID:     toUint(userID),
			Username:   toString(username),
			Method:     method,
			Path:       c.Request.URL.Path,
			Action:     action,
			Module:     module,
			TargetID:   extractTargetID(c.Request.URL.Path),
			IP:         c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			Status:     statusVal,
			StatusCode: status,
			Latency:    latency.Milliseconds(),
		}

		// 异步保存日志
		go func() {
			database.DB.Create(&log)
		}()

		// 记录到控制台
		gin.DefaultWriter.Write([]byte(
			formatLog(log, latency, requestBody),
		))
	}
}

// parseOperation 解析操作模块和动作
func parseOperation(path, method string) (module, action string) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		return "unknown", method
	}

	// 跳过 api/v1 前缀
	idx := 0
	for i, p := range parts {
		if p == "api" || p == "v1" {
			idx = i + 1
		}
	}
	if idx >= len(parts) {
		return "unknown", method
	}

	module = parts[idx]

	// 判断是否为管理操作
	if module == "admin" && idx+1 < len(parts) {
		module = parts[idx+1]
	}

	// 根据 HTTP 方法和路径确定动作
	switch method {
	case "POST":
		action = "创建"
	case "PUT", "PATCH":
		action = "更新"
	case "DELETE":
		action = "删除"
	default:
		action = method
	}

	// 特殊处理
	if strings.Contains(path, "/register") {
		action = "报名"
		module = "activity"
	}
	if strings.Contains(path, "/login") {
		action = "登录"
		module = "auth"
	}
	if strings.Contains(path, "/password") {
		action = "修改密码"
		module = "user"
	}
	if strings.Contains(path, "/favorites") {
		action = "收藏"
		module = "favorite"
	}
	if strings.Contains(path, "/comments") {
		action = "评论"
		module = "comment"
	}
	if strings.Contains(path, "/upload") {
		action = "上传文件"
		module = "upload"
	}

	return module, action
}

// extractTargetID 从路径中提取目标ID
func extractTargetID(path string) uint {
	parts := strings.Split(path, "/")
	for i := len(parts) - 1; i >= 0; i-- {
		if id := parseUint(parts[i]); id > 0 {
			return id
		}
	}
	return 0
}

// parseUint 字符串转 uint
func parseUint(s string) uint {
	var id uint
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		id = id*10 + uint(c-'0')
	}
	return id
}

// toUint 转换 interface{} 到 uint
func toUint(v interface{}) uint {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case uint:
		return val
	case int:
		return uint(val)
	case float64:
		return uint(val)
	default:
		return 0
	}
}

// toString 转换 interface{} 到 string
func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	default:
		return ""
	}
}

// formatLog 格式化日志输出
func formatLog(log models.OperationLog, latency time.Duration, body string) string {
	data, _ := json.Marshal(map[string]interface{}{
		"time":       time.Now().Format("2006-01-02 15:04:05"),
		"user":       log.Username,
		"module":     log.Module,
		"action":     log.Action,
		"target_id":  log.TargetID,
		"ip":         log.IP,
		"status":     log.Status,
		"latency_ms": latency.Milliseconds(),
	})
	return string(data) + "\n"
}
