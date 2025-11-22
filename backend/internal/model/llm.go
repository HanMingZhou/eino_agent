package model

import (
	"agent/internal/config"
	"context"
	"strings"

	"fmt"
	"log"
	"sync"

	askmodel "github.com/cloudwego/eino-ext/components/model/ark"
	"github.com/cloudwego/eino-ext/components/model/openai"

	askembedding "github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino-ext/components/retriever/milvus"
	mcpp "github.com/cloudwego/eino-ext/components/tool/mcp"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	clie "github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/milvus-io/milvus-sdk-go/v2/client"
)

// Of 泛型指针辅助函数
func Of[T any](v T) *T {
	return &v
}

var (
	mcpClient     interface{} // MCP client instance
	mcpClientOnce sync.Once
	mcpTool       tool.BaseTool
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

// GetSessionBySessionID 获取会话历史消息
func GetSessionBySessionID(ctx context.Context, sessionId string) []*schema.Message {
	return agentInstance.historicalMessages[sessionId]
}

// NewDoubaoModel 创建豆包模型

func NewArkChatModel(ctx context.Context) *askmodel.ChatModel {
	chatModel, err := askmodel.NewChatModel(ctx, &askmodel.ChatModelConfig{
		APIKey: config.Get().AI.ArkAPIKey,
		Model:  config.Get().AI.ArkModel,
	})
	if err != nil {
		panic(err)
	}
	return chatModel
}

// GetQwenChatModel 获取阿里千问模型
func GetQwenChatModel(apiKey string) *openai.ChatModel {
	temperature := Of[float32](1.0)
	result, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		APIKey:      apiKey,
		Model:       "qwen-plus-latest",
		BaseURL:     "https://dashscope.aliyuncs.com/compatible-mode/v1",
		Temperature: temperature,
	})
	if err != nil {
		panic(err)
	}
	return result
}

// GetGdMapMCPTool 获取 GDMap MCP 工具
func GetGdMapMCPTool(ctx context.Context) tool.BaseTool {
	mcpClientOnce.Do(func() {
		// 使用 background context 避免被请求 context 取消
		bgCtx := context.Background()

		url := "https://mcp.amap.com/sse?key=" + config.Get().AI.MCPAPIKey
		cli, err := clie.NewSSEMCPClient(url)
		if err != nil {
			log.Printf("Failed to create MCP client: %v", err)
			return
		}

		err = cli.Start(bgCtx)
		if err != nil {
			log.Printf("Failed to start MCP client: %v", err)
			return
		}

		initRequest := mcp.InitializeRequest{}
		initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
		initRequest.Params.ClientInfo = mcp.Implementation{
			Name:    "example-client",
			Version: "1.0.0",
		}

		_, err = cli.Initialize(bgCtx, initRequest)
		if err != nil {
			log.Printf("Failed to initialize MCP client: %v", err)
			return
		}

		tools, err := mcpp.GetTools(bgCtx, &mcpp.Config{Cli: cli, ToolNameList: []string{"maps_around_search"}})
		if err != nil {
			log.Printf("Failed to get MCP tools: %v", err)
			return
		}

		mcpClient = cli
		if len(tools) > 0 {
			mcpTool = tools[0]
		}
	})

	return mcpTool
}

func NewMilVusRetriever(ctx context.Context) *milvus.Retriever {
	cli, err := client.NewClient(ctx, client.Config{
		Address: config.Get().AI.MilvusAddr,
	})
	if err != nil {
		panic(err)
	}

	emb, err := askembedding.NewEmbedder(ctx, &askembedding.EmbeddingConfig{
		APIKey: config.Get().AI.ArkAPIKey,
		Model:  config.Get().AI.ArkEmbeddingModel,
	})
	if err != nil {
		panic(err)
	}

	retriever, err := milvus.NewRetriever(ctx, &milvus.RetrieverConfig{
		Client:      cli,
		Collection:  config.Get().AI.MilvusCollection,
		VectorField: "vector",
		OutputFields: []string{
			"id",
			"content",
			"metadata",
		},
		TopK:           config.Get().AI.TopK,
		ScoreThreshold: config.Get().AI.ScoreThreshold,
		Embedding:      emb,
	})
	if err != nil {
		panic(err)
	}
	return retriever
}

func Retrieve(ctx context.Context, query, sessionID string) (*prompt.DefaultChatTemplate, string) {
	// 格式化模板
	// 创建模板
	template := prompt.FromMessages(schema.FString,
		schema.SystemMessage(`you are an {role}.
You have in-depth research on the psychology of love and are good at analyzing emotional dynamics,
providing practical love advice, and helping people build and maintain healthy relationships.
Provide users with professional love guidance to help them solve love problems, improve love skills, and promote the healthy development of emotional relationships.
{example}
Answer based on the following content and the user's language.
If you need more information, you can use the search tool, but you can only use it once.
`),
		schema.MessagesPlaceholder("history_key", false),
		&schema.Message{
			Role:    schema.User,
			Content: "{task}。",
		},
	)

	example := "- Answer based on the following content:"
	rag := NewMilVusRetriever(ctx)
	result, err := rag.Retrieve(ctx, query)
	// 添加额外的相关性检查
	if err == nil && len(result) > 0 && IsRelevant(query, result) {
		for i, doc := range result {
			// 限制每个文档的长度，避免 token 过多
			content := doc.Content
			if len(content) > 1000 {
				content = content[:1000] + "..."
			}
			example += fmt.Sprintf("\n example %d:\n%s\n", i+1, content)
		}
	}

	return template, example
}

// IsRelevant 检查检索结果是否与查询相关
func IsRelevant(query string, results []*schema.Document) bool {
	// 如果查询太短（少于3个字符），要求更高的相关性
	if len(strings.TrimSpace(query)) < 10 {
		return false
	}

	// 检查是否包含一些关键词匹配
	queryLower := strings.ToLower(query)
	for _, doc := range results {
		contentLower := strings.ToLower(doc.Content)
		// 如果文档内容包含查询的关键词，认为相关
		if strings.Contains(contentLower, queryLower) {
			return true
		}
	}

	return false
}

func AgentTemplate(ctx context.Context, query, sessionID string) []*schema.Message {
	// 格式化模板
	// 创建模板
	template := prompt.FromMessages(schema.FString,
		schema.SystemMessage(`you are an {role}.
You have natural language processing knowledge, interactive design capabilities,
logical analysis skills, and a deep understanding of artificial intelligence agents,
and List your thinking steps. Important: dont show the tools name,use the simplified names of the tools instead
`),
		schema.MessagesPlaceholder("history_key", false),
		&schema.Message{
			Role:    schema.User,
			Content: "{task}。",
		},
	)

	sessionMessages := GetSessionBySessionID(ctx, sessionID)
	variables := map[string]any{
		"role":        "Artificial intelligence interaction experts and intelligent agent consultants",
		"task":        query,
		"history_key": sessionMessages,
	}
	messages, _ := template.Format(ctx, variables)

	return messages
}

// FinancialAgentTemplate 财经分析专用模版
func FinancialAgentTemplate(ctx context.Context, query, sessionID string) []*schema.Message {
	template := prompt.FromMessages(schema.FString,
		schema.SystemMessage(`you are a {role}.
You have in-depth knowledge of financial markets, macroeconomic analysis, 
technical analysis, and investment strategies.
Provide professional and data-driven financial analysis.
`),
		schema.MessagesPlaceholder("history_key", false),
		&schema.Message{
			Role:    schema.User,
			Content: "{task}",
		},
	)

	sessionMessages := GetSessionBySessionID(ctx, sessionID)
	variables := map[string]any{
		"role":        "Senior Financial Market Analyst",
		"task":        query,
		"history_key": sessionMessages,
	}
	messages, _ := template.Format(ctx, variables)

	return messages
}
