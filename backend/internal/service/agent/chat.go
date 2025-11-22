package agent

import (
	"agent/internal/model"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

var (
	// agentInstance 全局 Agent 实例
	agentInstance = &Agent{
		historicalMessages: make(map[string][]*schema.Message),
	}
)

type Agent struct {
	historicalMessages map[string][]*schema.Message
}

// ChatStreamResponse SSE响应结构
type ChatStreamResponse struct {
	Content  string `json:"content"`
	Thinking bool   `json:"thinking"`
	Done     bool   `json:"done"`
}

// ChainAgentStream 流式链式 Agent
func ChainAgentStream(ctx context.Context, query, sessionID string) {
	// 从 context 中获取 gin.Context
	c, ok := ctx.Value("gin_context").(*gin.Context)
	if !ok {
		return
	}

	// 设置 SSE 响应头
	c.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	c.Writer.Header().Set("Access-Control-Allow-Headers", "Cache-Control")

	chatModel := model.NewArkChatModel(ctx)

	retrieves, example := model.Retrieve(ctx, query, sessionID)
	sessionMessages := GetSessionBySessionID(ctx, sessionID)
	variables := map[string]any{
		"role":        "expert in the field of relationships with many years of experience",
		"example":     example,
		"task":        query,
		"history_key": sessionMessages,
	}
	messages, _ := retrieves.Format(ctx, variables)

	reader, err := chatModel.Stream(ctx, messages)
	if err != nil {
		sendError(c, err)
	}
	defer reader.Close()

	c.Writer.WriteHeader(200)
	c.Writer.Flush()

	var fullContent strings.Builder
	var chunk *schema.Message
	for {
		chunk, err = reader.Recv()
		if err != nil {
			c.Writer.Write([]byte("data: {\"content\":\"\",\"done\":true}\n\n"))
			c.Writer.Flush()
			break
		}
		fullContent.Write([]byte(chunk.Content))
		resp := ChatStreamResponse{
			Content: chunk.Content,
			Done:    false,
		}
		data, _ := json.Marshal(resp)
		c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", data)))
		c.Writer.Flush()
	}

	finalContent := fullContent.String()
	agentInstance.historicalMessages[sessionID] = append(agentInstance.historicalMessages[sessionID],
		schema.UserMessage(query),
		schema.AssistantMessage(finalContent, nil))

	// TODO: 未来在这里保存到数据库和缓存
	// if repo != nil {
	// 	repo.CreateMessage(ctx, &model.Message{
	// 		SessionID: sessionID,
	// 		Role:      "user",
	// 		Content:   query,
	// 	})
	// 	repo.CreateMessage(ctx, &model.Message{
	// 		SessionID: sessionID,
	// 		Role:      "assistant",
	// 		Content:   finalContent,
	// 	})
	// }

	if err != io.EOF {
		sendError(c, err)
	}
}

func sendError(c *gin.Context, err error) {
	// 发送错误信息
	errorData := map[string]any{
		"error": err.Error(),
		"done":  true,
	}
	jsonData, _ := json.Marshal(errorData)
	c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", jsonData)))
	c.Writer.Flush()
}

// GetSessionBySessionID 获取会话历史消息
func GetSessionBySessionID(ctx context.Context, sessionId string) []*schema.Message {
	return agentInstance.historicalMessages[sessionId]
}
