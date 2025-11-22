package agent

import (
	"agent/internal/model"
	"agent/internal/tools/download"
	"agent/internal/tools/file"
	"agent/internal/tools/pdf"
	"agent/internal/tools/terminal"
	"agent/internal/tools/websearch"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

// ReactAgentStream 流式 React Agent
func ReactAgentStream(ctx context.Context, query, sessionID string) {
	chatModel := model.NewArkChatModel(ctx)

	// toolCallChecker 用于检查从流中读取的消息是否包含工具调用。
	toolCallChecker := func(ctx context.Context, sr *schema.StreamReader[*schema.Message]) (bool, error) {
		// 确保在函数退出时关闭流读取器，以防资源泄漏。
		defer sr.Close()
		// 无限循环，用于持续从流中读取消息。
		for {
			// 从流中接收一条消息。如果流中没有新消息，此调用会阻塞。
			msg, err := sr.Recv()
			// 检查接收过程中是否发生错误。
			if err != nil {
				// 如果错误是 io.EOF，表示流已正常结束，没有更多消息了。
				if errors.Is(err, io.EOF) {
					// 正常结束，跳出循环。
					break
				}
				// 如果是其他类型的错误，则直接返回错误。
				return false, err
			}
			// 检查收到的消息是否包含任何工具调用。
			if len(msg.ToolCalls) > 0 {
				// 如果找到工具调用，立即返回 true，表示检查成功。
				return true, nil
			}
		}
		// 如果完整遍历了流而没有找到任何工具调用，则返回 false。
		return false, nil
	}

	raAgent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: []tool.BaseTool{
				pdf.NewPDFGenerationTool(),
				websearch.NewWebSearchTool(),
				download.NewResourceDownloadTool(),
				websearch.NewPhotoSearchTool(),
				file.NewFileOperationTool(),
				terminal.NewTerminalOperationTool(),
				model.GetGdMapMCPTool(ctx),
			},
			ExecuteSequentially: false,
		},
		StreamToolCallChecker: toolCallChecker,
	})
	if err != nil {
		return
	}

	// 创建prompt
	template := model.AgentTemplate(ctx, query, sessionID)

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

	c.Writer.WriteHeader(200)
	c.Writer.Flush()

	resp, err := raAgent.Stream(ctx, template, agent.WithComposeOptions(compose.WithCallbacks(&LoggerCallback{c: c})))
	if err != nil {
		sendError(c, err)
		return
	}
	defer resp.Close()
	data := ctx.Value("data")
	if data != nil {
		for _, v := range data.(string) {
			resps := ChatStreamResponse{
				Content:  string(v),
				Thinking: false,
				Done:     true,
			}
			d, _ := json.Marshal(resps)
			c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", d)))
			c.Writer.Flush()
			time.Sleep(100 * time.Microsecond)
		}
	}
	respss := ChatStreamResponse{
		Content:  "",
		Thinking: false,
		Done:     true,
	}
	d, _ := json.Marshal(respss)
	c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", d)))
	c.Writer.Flush()
}

type LoggerCallback struct {
	callbacks.HandlerBuilder // 可以用 callbacks.HandlerBuilder 来辅助实现 callback
	c                        *gin.Context
}

func (cb *LoggerCallback) OnStart(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
	//fmt.Println("==================")
	//inputStr, _ := gjson.MarshalIndent(input, "", "  ")
	//fmt.Printf("[OnStart] %s\n", string(inputStr))
	return ctx
}

func (cb *LoggerCallback) OnEnd(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
	//fmt.Println("=========[OnEnd]=========")
	//outputStr, _ := gjson.MarshalIndent(output, "", "  ")

	//fmt.Println(string(outputStr))
	return ctx
}

func (cb *LoggerCallback) OnError(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
	// 忽略 context canceled 错误，这是客户端断开连接的正常情况
	if errors.Is(err, context.Canceled) {
		return ctx
	}
	fmt.Println("=========[OnError]=========")
	fmt.Println(err, "\ninfo.Name:", info.Name)
	return ctx
}

func (cb *LoggerCallback) OnEndWithStreamOutput(ctx context.Context, info *callbacks.RunInfo,
	output *schema.StreamReader[callbacks.CallbackOutput]) context.Context {
	c := cb.c
	var wg sync.WaitGroup
	wg.Add(1)
	var tol string
	go func(tol *string) {
		defer wg.Done()

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("[OnEndStream] panic err:", err)
			}
		}()

		defer output.Close() // remember to close the stream in defer
		fmt.Println("=========[OnEndStream]=========")
		tol2 := ""
		for {
			if output == nil {
				return
			}
			frame, err := output.Recv()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				// 忽略 context canceled 错误
				if !errors.Is(err, context.Canceled) {
					fmt.Printf("internal error: %s\n", err)
				}
				return
			}
			s, _ := json.Marshal(frame)
			if info.Name == react.ToolsNodeName {
				var toolResp []ToolResponse
				err = json.Unmarshal(s, &toolResp)
				if err != nil {
					fmt.Printf("internal error: %s\n", err)
					return
				}
				var data2 []SearchResult
				if len(toolResp) == 0 {
					fmt.Println("warning: toolResp is empty")
					return
				}
				err = json.Unmarshal([]byte(toolResp[0].Content), &data2)
				if err != nil {
					return
				}
				for _, data3 := range data2 {
					resp := ChatStreamResponse{
						Content: fmt.Sprintf("Date: %s\nDisplayedLink: %s\nLink: %s\nPosition: %d\nSnippet: %s\nSnippetHighlightedWords: %s\nThumbnail: %s\nTitle: %s\n\n",
							data3.Date, data3.DisplayedLink, data3.Link, data3.Position, data3.Snippet, data3.SnippetHighlightedWords, data3.Thumbnail, data3.Title),
						Thinking: true,
						Done:     false,
					}
					// 序列化响应对象
					d, _ := json.Marshal(resp)
					// 使用 SSE 格式发送数据
					c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", d)))
					c.Writer.Flush() // 立即发送数据
					fmt.Printf("%s", resp.Content)
					time.Sleep(100 * time.Microsecond)
				}
				return
			} else if info.Name == react.ModelNodeName {
				var data CallbackOutput
				err = json.Unmarshal(s, &data)
				if err != nil {
					fmt.Printf("%s", string(s))
					str := "\n" + string(s) + "\n\n\n"
					for _, char := range str {
						resp := ChatStreamResponse{
							Content:  string(char),
							Thinking: true,
							Done:     false,
						}
						d, _ := json.Marshal(resp)
						c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", d)))
						c.Writer.Flush()
					}
					return
				}
				resp := ChatStreamResponse{
					Content:  data.Message.Content,
					Thinking: true,
					Done:     false,
				}
				d, _ := json.Marshal(resp)
				c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", d)))
				c.Writer.Flush()
				*tol += data.Message.Content
				tol2 += data.Message.Content
			} else if info.Name == react.GraphName {
				var message schema.Message
				err = json.Unmarshal(s, &message)
				if err != nil {
					fmt.Printf("%s", string(s))
					str := "\n" + string(s) + "\n"
					for _, char := range str {
						resp := ChatStreamResponse{
							Content:  string(char),
							Thinking: false,
							Done:     false,
						}
						d, _ := json.Marshal(resp)
						c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", d)))
						c.Writer.Flush()
					}
					return
				}
				resp := ChatStreamResponse{
					Content:  message.Content,
					Thinking: false,
					Done:     false,
				}
				d, _ := json.Marshal(resp)
				c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", d)))
				c.Writer.Flush()
				*tol += message.Content
				tol2 += message.Content
			}
		}
		fmt.Printf("%s:%s\n", info.Name, tol2)
	}(&tol)
	wg.Wait()
	ctx = context.WithValue(ctx, "data", tol)
	return ctx
}

func (cb *LoggerCallback) OnStartWithStreamInput(ctx context.Context, info *callbacks.RunInfo,
	input *schema.StreamReader[callbacks.CallbackInput]) context.Context {
	defer input.Close()
	return ctx
}

type ToolResponse struct {
	Role       string `json:"role"`
	Content    string `json:"content"`
	ToolCallID string `json:"tool_call_id"`
	ToolName   string `json:"tool_name"`
}

type SearchResult struct {
	Date                    string   `json:"date"`
	DisplayedLink           string   `json:"displayed_link"`
	Link                    string   `json:"link"`
	Position                int      `json:"position"`
	Snippet                 string   `json:"snippet"`
	SnippetHighlightedWords []string `json:"snippet_highlighted_words"`
	Thumbnail               string   `json:"thumbnail,omitempty"` // omitempty 表示字段为空时省略
	Title                   string   `json:"title"`
}

type CallbackOutput struct {
	// Message is the message generated by the model.
	Message *schema.Message
	// Config is the config for the model.
	Config *Config
	// TokenUsage is the token usage of this request.
	TokenUsage *TokenUsage
	// Extra is the extra information for the callback.
	Extra map[string]any
}

type TokenUsage struct {
	// PromptTokens is the number of prompt tokens, including all the input tokens of this request.
	PromptTokens int
	// PromptTokenDetails is a breakdown of the prompt tokens.
	PromptTokenDetails any
	// CompletionTokens is the number of completion tokens.
	CompletionTokens int
	// TotalTokens is the total number of tokens.
	TotalTokens int
}

type Config struct {
	// Model is the model name.
	Model string
	// MaxTokens is the max number of tokens, if reached the max tokens, the model will stop generating, and mostly return an finish reason of "length".
	MaxTokens int
	// Temperature is the temperature, which controls the randomness of the model.
	Temperature float32
	// TopP is the top p, which controls the diversity of the model.
	TopP float32
	// Stop is the stop words, which controls the stopping condition of the model.
	Stop []string
}
