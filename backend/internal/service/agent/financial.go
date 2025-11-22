package agent

import (
	"agent/internal/model"
	"agent/internal/tools/financial"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

// FinancialAnalysisStream 财经分析流式接口
// 使用 Graph 实现：模型判断 → 分支到工具 → 工具执行 → 模型分析
func FinancialAnalysisStream(ctx context.Context, query string, sessionID string) {
	// 从 context 中获取 gin.Context
	c, ok := ctx.Value("gin_context").(*gin.Context)
	if !ok {
		return
	}

	// 创建聊天模型
	chatModel := model.NewArkChatModel(ctx)
	var err error

	// 设置 SSE 响应头
	c.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	c.Writer.Header().Set("Access-Control-Allow-Headers", "Cache-Control")

	c.Writer.WriteHeader(200)
	c.Writer.Flush()

	// 创建 Graph：输入 map[string]interface{} 输出 *schema.Message
	g := compose.NewGraph[map[string]interface{}, *schema.Message]()

	// 1. 决策节点：意图识别 + 工具选择
	decisionNode := compose.InvokableLambda(func(ctx context.Context, input map[string]interface{}) (output []*schema.Message, err error) {
		userQuery := input["query"].(string)
		userSessionID := input["sessionID"].(string)

		decisionQuery := `你是一个财经分析助手的意图识别模块。请分析用户的问题，判断用户的意图：

用户问题：` + userQuery + `

判断规则：
1. 如果用户只是打招呼、闲聊、问候（如"你好"、"hi"、"在吗"、"怎么样"等），请回答：none
2. 如果用户询问美股相关（纳斯达克、特斯拉、苹果、标普500等），请回答：yahoo
3. 如果用户询问A股相关（上证、茅台、比亚迪、创业板等），请回答：cls
4. 如果用户询问财经分析但未明确市场，默认回答：yahoo

请只回答一个单词：none、yahoo 或 cls`

		// 返回消息给 ChatModel 节点处理
		return model.FinancialAgentTemplate(ctx, decisionQuery, userSessionID), nil
	})

	// 1.5. 解析决策结果节点
	parseDecisionNode := compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (output map[string]interface{}, err error) {
		// 从 ChatModel 的输出中解析工具选择
		toolChoice := strings.ToLower(strings.TrimSpace(input.Content))

		// 从 context 中获取原始输入（这里需要通过其他方式传递）
		// 暂时硬编码，后面可以优化
		return map[string]interface{}{
			"query":       query,
			"sessionID":   sessionID,
			"tool_choice": toolChoice,
		}, nil
	})

	// 2. Yahoo 工具节点
	yahooNode := compose.InvokableLambda(func(ctx context.Context, input map[string]interface{}) (output map[string]interface{}, err error) {
		userQuery := input["query"].(string)
		userSessionID := input["sessionID"].(string)

		yahooTool := &financial.YahooMarketAnalysisTool{}
		yahooResp, err := yahooTool.Analyze(ctx, &financial.YahooMarketAnalysisRequest{Query: userQuery})
		if err != nil {
			return nil, err
		}

		return map[string]interface{}{
			"query":       userQuery,
			"sessionID":   userSessionID,
			"tool_result": yahooResp.Analysis,
			"tool_used":   "Yahoo Finance",
		}, nil
	})

	// 3. CLS 工具节点
	clsNode := compose.InvokableLambda(func(ctx context.Context, input map[string]interface{}) (output map[string]interface{}, err error) {
		userQuery := input["query"].(string)
		userSessionID := input["sessionID"].(string)

		clsTool := &financial.ClsMarketAnalysisTool{}
		clsResp, err := clsTool.Analyze(ctx, &financial.ClsMarketAnalysisRequest{Query: userQuery})
		if err != nil {
			return nil, err
		}

		return map[string]interface{}{
			"query":       userQuery,
			"sessionID":   userSessionID,
			"tool_result": clsResp.Analysis,
			"tool_used":   "财联社",
		}, nil
	})

	// 3.5. 直接回复节点（处理闲聊）
	chatNode := compose.InvokableLambda(func(ctx context.Context, input map[string]interface{}) (output []*schema.Message, err error) {
		userQuery := input["query"].(string)
		userSessionID := input["sessionID"].(string)

		chatQuery := `你是一个专业的财经分析助手。用户向你打招呼或闲聊。

用户问题：` + userQuery + `

请友好地回复用户，并简单介绍你的功能：
- 可以分析美股市场（纳斯达克、标普500、特斯拉等）
- 可以分析A股市场（上证指数、茅台、比亚迪等）
- 提供实时数据和专业分析

保持简短友好，不要超过100字。`

		// 返回消息给 ChatModel 节点处理
		return model.FinancialAgentTemplate(ctx, chatQuery, userSessionID), nil
	})

	// 4. 分析节点：准备分析消息给 ChatModel
	analysisNode := compose.InvokableLambda(func(ctx context.Context, input map[string]interface{}) (output []*schema.Message, err error) {
		userQuery := input["query"].(string)
		userSessionID := input["sessionID"].(string)
		toolResult := input["tool_result"].(string)
		toolUsed := input["tool_used"].(string)

		analysisQuery := `用户问题：` + userQuery + `

获取的市场数据（来自` + toolUsed + `）：
` + toolResult + `

请基于上述数据进行专业分析，包括：
- 【数据解读】：关键数据的含义
- 【资金流向】：主力资金、北向资金、ETF动向
- 【宏观政策】：央行政策、经济数据影响
- 【行业催化】：政策利好、技术突破
- 【技术分析】：趋势判断、支撑压力
- 【风险提示】：潜在风险、市场情绪
- 【投资建议】：前瞻性判断和建议

使用 Markdown 格式，重要数据用**加粗**标注。`

		// 返回消息给 ChatModel 节点处理
		return model.FinancialAgentTemplate(ctx, analysisQuery, userSessionID), nil
	})

	// 4.5. 流式输出节点
	streamOutputNode := compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (output *schema.Message, err error) {
		// 实时流式发送分析结果
		sendStreamMessage(c, input.Content)
		return input, nil
	})

	// 5. 注册节点
	err = g.AddLambdaNode("decision", decisionNode)
	if err != nil {
		sendError(c, fmt.Errorf("failed to add decision node: %w", err))
		return
	}
	err = g.AddChatModelNode("decision_model", chatModel) // ChatModel 节点处理决策
	if err != nil {
		sendError(c, fmt.Errorf("failed to add decision_model node: %w", err))
		return
	}
	err = g.AddLambdaNode("parse_decision", parseDecisionNode)
	if err != nil {
		sendError(c, fmt.Errorf("failed to add parse_decision node: %w", err))
		return
	}
	err = g.AddLambdaNode("chat", chatNode) // 闲聊节点
	if err != nil {
		sendError(c, fmt.Errorf("failed to add chat node: %w", err))
		return
	}
	err = g.AddChatModelNode("chat_model", chatModel) // 闲聊 ChatModel
	if err != nil {
		sendError(c, fmt.Errorf("failed to add chat_model node: %w", err))
		return
	}
	err = g.AddLambdaNode("yahoo", yahooNode)
	if err != nil {
		sendError(c, fmt.Errorf("failed to add yahoo node: %w", err))
		return
	}
	err = g.AddLambdaNode("cls", clsNode)
	if err != nil {
		sendError(c, fmt.Errorf("failed to add cls node: %w", err))
		return
	}
	err = g.AddLambdaNode("analysis", analysisNode)
	if err != nil {
		sendError(c, fmt.Errorf("failed to add analysis node: %w", err))
		return
	}
	err = g.AddChatModelNode("analysis_model", chatModel) // ChatModel 节点处理分析
	if err != nil {
		sendError(c, fmt.Errorf("failed to add analysis_model node: %w", err))
		return
	}
	err = g.AddLambdaNode("stream_output", streamOutputNode)
	if err != nil {
		sendError(c, fmt.Errorf("failed to add stream_output node: %w", err))
		return
	}

	// 6. 添加分支：根据意图路由
	g.AddBranch("parse_decision", compose.NewGraphBranch(
		func(ctx context.Context, in map[string]interface{}) (endNode string, err error) {
			toolChoice := in["tool_choice"].(string)
			// 闲聊/打招呼
			if strings.Contains(toolChoice, "none") {
				return "chat", nil
			}
			// A股数据
			if strings.Contains(toolChoice, "cls") {
				return "cls", nil
			}
			// 美股数据
			if strings.Contains(toolChoice, "yahoo") {
				return "yahoo", nil
			}
			// 默认闲聊
			return "chat", nil
		},
		map[string]bool{"chat": true, "yahoo": true, "cls": true}),
	)

	// 7. 连接边
	err = g.AddEdge(compose.START, "decision")
	if err != nil {
		sendError(c, fmt.Errorf("failed to add START->decision edge: %w", err))
		return
	}
	err = g.AddEdge("decision", "decision_model")
	if err != nil {
		sendError(c, fmt.Errorf("failed to add decision->decision_model edge: %w", err))
		return
	}
	err = g.AddEdge("decision_model", "parse_decision")
	if err != nil {
		sendError(c, fmt.Errorf("failed to add decision_model->parse_decision edge: %w", err))
		return
	}
	// 闲聊路径：chat -> chat_model -> stream_output -> END
	err = g.AddEdge("chat", "chat_model")
	if err != nil {
		sendError(c, fmt.Errorf("failed to add chat->chat_model edge: %w", err))
		return
	}
	err = g.AddEdge("chat_model", "stream_output")
	if err != nil {
		sendError(c, fmt.Errorf("failed to add chat_model->stream_output edge: %w", err))
		return
	}
	// 工具路径：yahoo/cls -> analysis -> analysis_model -> stream_output -> END
	err = g.AddEdge("yahoo", "analysis")
	if err != nil {
		sendError(c, fmt.Errorf("failed to add yahoo->analysis edge: %w", err))
		return
	}
	err = g.AddEdge("cls", "analysis")
	if err != nil {
		sendError(c, fmt.Errorf("failed to add cls->analysis edge: %w", err))
		return
	}
	err = g.AddEdge("analysis", "analysis_model")
	if err != nil {
		sendError(c, fmt.Errorf("failed to add analysis->analysis_model edge: %w", err))
		return
	}
	err = g.AddEdge("analysis_model", "stream_output")
	if err != nil {
		sendError(c, fmt.Errorf("failed to add analysis_model->stream_output edge: %w", err))
		return
	}
	err = g.AddEdge("stream_output", compose.END)
	if err != nil {
		sendError(c, fmt.Errorf("failed to add stream_output->END edge: %w", err))
		return
	}

	// 8. 编译 Graph
	runner, err := g.Compile(ctx)
	if err != nil {
		sendError(c, fmt.Errorf("failed to compile graph: %w", err))
		return
	}

	// 9. 执行 Graph
	_, err = runner.Invoke(ctx, map[string]interface{}{
		"query":     query,
		"sessionID": sessionID,
	})
	if err != nil {
		sendError(c, fmt.Errorf("failed to execute graph: %w", err))
		return
	}

	// 发送完成信号
	sendDone(c)
}

// FinancialLoggerCallback 财经分析日志回调
type FinancialLoggerCallback struct {
	callbacks.HandlerBuilder
	c *gin.Context
}

// OnStart 开始时的回调
func (l *FinancialLoggerCallback) OnStart(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
	return ctx
}

// OnEnd 结束时的回调
func (l *FinancialLoggerCallback) OnEnd(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
	return ctx
}

// OnError 错误时的回调
func (l *FinancialLoggerCallback) OnError(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
	return ctx
}

// OnStartWithStreamInput 流式输入开始时的回调
func (l *FinancialLoggerCallback) OnStartWithStreamInput(ctx context.Context, info *callbacks.RunInfo,
	input *schema.StreamReader[callbacks.CallbackInput]) context.Context {
	return ctx
}

// OnEndWithStreamOutput 流式输出结束时的回调
func (l *FinancialLoggerCallback) OnEndWithStreamOutput(ctx context.Context, info *callbacks.RunInfo,
	output *schema.StreamReader[callbacks.CallbackOutput]) context.Context {
	// 简单实现，不做特殊处理
	return ctx
}

// sendStreamMessage 发送流式消息
func sendStreamMessage(c *gin.Context, content string) {
	data := map[string]interface{}{
		"content": content,
		"done":    false,
	}
	jsonData, _ := json.Marshal(data)
	fmt.Fprintf(c.Writer, "data: %s\n\n", jsonData)
	c.Writer.Flush()
}

// sendDone 发送完成信号
func sendDone(c *gin.Context) {
	data := map[string]interface{}{
		"content": "",
		"done":    true,
	}
	jsonData, _ := json.Marshal(data)
	fmt.Fprintf(c.Writer, "data: %s\n\n", jsonData)
	c.Writer.Flush()
}
