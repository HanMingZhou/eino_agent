package handler

import (
	"agent/internal/tools/download"
	"agent/internal/tools/pdf"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/frame/g"
)

// GeneratePDFRequest PDF生成请求
type GeneratePDFRequest struct {
	Content  string `json:"content" binding:"required"`
	Title    string `json:"title"`
	Filename string `json:"filename"`
	Author   string `json:"author"`
	Subject  string `json:"subject"`
}

// GeneratePDFResponse PDF生成响应
type GeneratePDFResponse struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	FilePath string `json:"file_path"`
	FileName string `json:"file_name"`
}

// DownloadFileRequest 文件下载请求
type DownloadFileRequest struct {
	FilePath string `json:"file_path" binding:"required"`
}

// GeneratePDF 生成PDF接口
func GeneratePDF(c *gin.Context) {
	ctx := context.Background()

	var req GeneratePDFRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, GeneratePDFResponse{
			Success: false,
			Message: "参数错误: " + err.Error(),
		})
		return
	}

	// 设置默认值
	if req.Title == "" {
		req.Title = "财经分析报告"
	}
	if req.Filename == "" {
		req.Filename = fmt.Sprintf("financial_analysis_%s", time.Now().Format("20060102_150405"))
	}
	if req.Author == "" {
		req.Author = "AI财经分析助手"
	}
	if req.Subject == "" {
		req.Subject = "财经市场分析"
	}

	// 调用PDF生成工具
	pdfTool := pdf.NewPDFGenerationTool()

	// 使用 json.Marshal 正确处理特殊字符和转义
	pdfRequest := map[string]string{
		"filename": req.Filename,
		"content":  req.Content,
		"title":    req.Title,
		"author":   req.Author,
		"subject":  req.Subject,
	}

	argumentsJSON, err := json.Marshal(pdfRequest)
	if err != nil {
		g.Log().Errorf(ctx, "Failed to marshal PDF request: %v", err)
		c.JSON(http.StatusInternalServerError, GeneratePDFResponse{
			Success: false,
			Message: "参数序列化失败: " + err.Error(),
		})
		return
	}

	result, err := pdfTool.InvokableRun(ctx, string(argumentsJSON))
	if err != nil {
		g.Log().Errorf(ctx, "PDF generation failed: %v", err)
		c.JSON(http.StatusInternalServerError, GeneratePDFResponse{
			Success: false,
			Message: "PDF生成失败: " + err.Error(),
		})
		return
	}

	// 解析文件路径
	filePath := ""
	if len(result) > 0 {
		// result格式: "PDF generation successfully to resource/pdf/xxx.pdf"
		parts := splitByKeyword(result, "to ")
		if len(parts) > 1 {
			filePath = parts[1]
		}
	}

	c.JSON(http.StatusOK, GeneratePDFResponse{
		Success:  true,
		Message:  "PDF生成成功",
		FilePath: filePath,
		FileName: filepath.Base(filePath),
	})
}

// DownloadFile 下载文件接口
func DownloadFile(c *gin.Context) {
	ctx := context.Background()

	var req DownloadFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	// 安全检查：确保文件路径在允许的目录内
	allowedDirs := []string{"resource/pdf", "resource/download"}
	isAllowed := false
	for _, dir := range allowedDirs {
		if strings.HasPrefix(req.FilePath, dir) {
			isAllowed = true
			break
		}
	}

	if !isAllowed {
		g.Log().Warningf(ctx, "Attempted to access disallowed path: %s", req.FilePath)
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "不允许访问该文件路径: " + req.FilePath,
		})
		return
	}

	// 检查文件是否存在
	if _, err := os.Stat(req.FilePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "文件不存在",
		})
		return
	}

	g.Log().Infof(ctx, "Downloading file: %s", req.FilePath)

	// 设置响应头
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", "attachment; filename="+filepath.Base(req.FilePath))
	c.Header("Content-Type", "application/octet-stream")

	// 发送文件
	c.File(req.FilePath)
}

// DownloadResource 从URL下载资源
func DownloadResource(c *gin.Context) {
	ctx := context.Background()

	type DownloadResourceRequest struct {
		URL      string `json:"url" binding:"required"`
		Filename string `json:"filename"`
	}

	var req DownloadResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	// 调用下载工具
	downloadTool := download.NewResourceDownloadTool()
	argumentsJSON := fmt.Sprintf(`{"url": "%s", "filename": "%s"}`, req.URL, req.Filename)

	result, err := downloadTool.InvokableRun(ctx, argumentsJSON)
	if err != nil {
		g.Log().Errorf(ctx, "Resource download failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "资源下载失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": result,
	})
}

// splitByKeyword 辅助函数：按关键词分割字符串
func splitByKeyword(s, keyword string) []string {
	idx := len(s)
	for i := 0; i < len(s)-len(keyword)+1; i++ {
		if s[i:i+len(keyword)] == keyword {
			idx = i
			break
		}
	}
	if idx == len(s) {
		return []string{s}
	}
	return []string{s[:idx], s[idx+len(keyword):]}
}
