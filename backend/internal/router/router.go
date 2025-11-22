package router

import (
	"agent/internal/handler"
	"agent/internal/tools/middleware"

	"github.com/gin-gonic/gin"
)

// Setup 设置路由
func Setup(r *gin.Engine) {
	// 应用中间件
	r.Use(middleware.CORS())

	// 兼容前端的路由（无 /api 前缀）
	r.GET("/chatSteam", handler.ChatStream) // 注意：前端拼写是 chatSteam（Steam 而非 Stream）
	r.GET("/agentStream", handler.AgentStream)
	r.GET("/financialAnalysis", handler.FinancialAnalysisStream)

	// 导出功能路由（PDF生成和文件下载）
	r.POST("/generatePDF", handler.GeneratePDF)
	r.POST("/downloadFile", handler.DownloadFile)
	r.POST("/downloadResource", handler.DownloadResource)

	// 标准 API 路由（保留，方便未来迁移）
	api := r.Group("/api")
	{
		agent := api.Group("/agent")
		{
			agent.GET("/v1/chat/stream", handler.ChatStream)
			agent.GET("/v1/agent", handler.AgentStream)
			agent.GET("/v1/financial", handler.FinancialAnalysisStream)
		}

		// 导出功能 API
		exportAPI := api.Group("/export")
		{
			exportAPI.POST("/pdf", handler.GeneratePDF)
			exportAPI.POST("/download", handler.DownloadFile)
			exportAPI.POST("/resource", handler.DownloadResource)
		}
	}
}
