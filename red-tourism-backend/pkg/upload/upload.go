package upload

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"red-tourism-backend/config"

	"github.com/google/uuid"
)

func SaveFile(file *multipart.FileHeader) (string, error) {
	cfg := config.GlobalConfig.Upload

	// 检查文件大小
	if file.Size > cfg.MaxSize*1024*1024 {
		return "", fmt.Errorf("文件大小超过限制 %dMB", cfg.MaxSize)
	}

	// 检查文件类型
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(file.Filename), "."))
	allowed := false
	for _, t := range cfg.AllowedTypes {
		if t == ext {
			allowed = true
			break
		}
	}
	if !allowed {
		return "", fmt.Errorf("不支持的文件类型: %s", ext)
	}

	// 生成存储路径
	datePath := time.Now().Format("2006/01/02")
	dirPath := filepath.Join(cfg.Path, datePath)
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return "", fmt.Errorf("创建目录失败: %v", err)
	}

	filename := uuid.New().String() + "." + ext
	savePath := filepath.Join(dirPath, filename)

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	dst, err := os.Create(savePath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	buf := make([]byte, 32*1024)
	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			if _, writeErr := dst.Write(buf[:n]); writeErr != nil {
				return "", writeErr
			}
		}
		if readErr != nil {
			break
		}
	}

	// 返回相对 URL
	return fmt.Sprintf("/uploads/%s/%s", datePath, filename), nil
}
