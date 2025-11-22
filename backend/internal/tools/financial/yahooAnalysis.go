package financial

import (
	"agent/internal/tools/spider"
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/gogf/gf/v2/frame/g"
)

const (
	yahooToolName = "yahoo_market_analysis"
	yahooToolDesc = `获取雅虎财经（Yahoo Finance）的实时市场数据和新闻。

适用场景：
- 获取美股市场最新动态
- 获取纳斯达克、标普500、道琼斯指数相关新闻
- 获取美国上市公司（如特斯拉、苹果、微软等）的最新资讯
- 获取美股财报季信息
- 获取美联储货币政策相关新闻
- 获取全球市场对美股影响的新闻

输入参数：
- query: 查询需求描述，例如"获取当前美股市场动态"、"特斯拉最新新闻"

输出：雅虎财经的最新新闻数据，供进一步分析使用。`
)

// YahooMarketAnalysisRequest 雅虎财经分析请求
type YahooMarketAnalysisRequest struct {
	Query string `json:"query" jsonschema_description:"分析需求描述，例如：分析当前美股市场走势、特斯拉股票分析等"`
}

// YahooMarketAnalysisResponse 雅虎财经分析响应
type YahooMarketAnalysisResponse struct {
	Analysis string `json:"analysis" jsonschema_description:"美股市场分析报告"`
}

// YahooMarketAnalysisTool 雅虎财经分析工具
type YahooMarketAnalysisTool struct {
	Name string
	Desc string
}

// NewYahooMarketAnalysisTool 创建雅虎财经分析工具
func NewYahooMarketAnalysisTool() (tool.InvokableTool, error) {
	t := &YahooMarketAnalysisTool{
		Name: yahooToolName,
		Desc: yahooToolDesc,
	}

	toolInstance, err := utils.InferTool(t.Name, t.Desc, t.Analyze)
	if err != nil {
		return nil, fmt.Errorf("failed to infer yahoo analysis tool: %w", err)
	}
	return toolInstance, nil
}

// Analyze 获取雅虎财经数据
func (t *YahooMarketAnalysisTool) Analyze(ctx context.Context, request *YahooMarketAnalysisRequest) (*YahooMarketAnalysisResponse, error) {
	// 参数验证
	if request == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}
	if request.Query == "" {
		return nil, fmt.Errorf("query parameter is required")
	}

	g.Log().Infof(ctx, "Fetching Yahoo Finance data for query: %s", request.Query)

	// 抓取雅虎财经数据
	newsData, err := spider.GetYahooNewsV2()
	if err != nil {
		g.Log().Errorf(ctx, "Failed to fetch Yahoo news data: %v", err)
		return nil, fmt.Errorf("failed to fetch Yahoo news data: %w", err)
	}

	g.Log().Infof(ctx, "Successfully fetched Yahoo Finance data, length: %d bytes", len(newsData))

	// 直接返回原始数据，让外层 Agent 进行分析
	return &YahooMarketAnalysisResponse{
		Analysis: fmt.Sprintf("【雅虎财经最新数据】\n\n%s", newsData),
	}, nil
}
