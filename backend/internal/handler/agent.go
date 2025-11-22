package handler

import (
	"agent/internal/service/agent"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ChatStreamRequest 聊天流式请求
type ChatStreamRequest struct {
	Query     string `form:"query" binding:"required"`
	SessionID string `form:"session_id"`
}

// AgentStreamRequest Agent流式请求
type AgentStreamRequest struct {
	Query     string `form:"query" binding:"required"`
	SessionID string `form:"session_id"`
}

// ChatStream 聊天流式接口
func ChatStream(c *gin.Context) {
	var req ChatStreamRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 将 Gin Context 传递到业务层
	ctx := context.WithValue(c.Request.Context(), "gin_context", c)
	agent.ChainAgentStream(ctx, req.Query, req.SessionID)
}

// AgentStream Agent流式接口
func AgentStream(c *gin.Context) {
	var req AgentStreamRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 将 Gin Context 传递到业务层
	ctx := context.WithValue(c.Request.Context(), "gin_context", c)
	agent.ReactAgentStream(ctx, req.Query, req.SessionID)
}

// FinancialAnalysisRequest 财经分析请求
type FinancialAnalysisRequest struct {
	Query     string `form:"query" binding:"required"`
	SessionID string `form:"session_id"`
}

// FinancialAnalysisStream 财经分析流式接口
func FinancialAnalysisStream(c *gin.Context) {
	var req FinancialAnalysisRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 将 Gin Context 传递到业务层
	ctx := context.WithValue(c.Request.Context(), "gin_context", c)
	agent.FinancialAnalysisStream(ctx, req.Query, req.SessionID)
}
