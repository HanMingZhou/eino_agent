package financial

import (
	"agent/internal/tools/spider"
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/gogf/gf/v2/frame/g"
)

const (
	clsToolName = "cls_market_analysis"
	clsToolDesc = `获取财联社（CLS.CN）的实时A股市场数据和新闻。

适用场景：
- 获取A股市场最新动态
- 获取上证指数、深证成指、创业板指数相关新闻
- 获取A股上市公司（如茅台、比亚迪、宁德时代等）的最新资讯
- 获取最新政策动向和资金流向
- 获取北向资金动态
- 获取中国宏观经济政策相关新闻

输入参数：
- query: 查询需求描述，例如"获取A股市场动态"、"茅台最新新闻"

输出：财联社的最新新闻数据（包括深度文章、电报、指数数据），供进一步分析使用。`
	clsMaxStep     = 5
	clsSpiderDelay = 8 * time.Second
)

// ClsMarketAnalysisRequest 财联社市场分析请求
type ClsMarketAnalysisRequest struct {
	Query string `json:"query" jsonschema_description:"分析需求描述，例如：分析A股市场走势、上证指数分析、茅台股票分析等"`
}

// ClsMarketAnalysisResponse 财联社市场分析响应
type ClsMarketAnalysisResponse struct {
	Analysis string `json:"analysis" jsonschema_description:"A股市场分析报告"`
}

// ClsMarketAnalysisTool 财联社市场分析工具
type ClsMarketAnalysisTool struct {
	Name string
	Desc string
}

// NewClsMarketAnalysisTool 创建财联社市场分析工具
func NewClsMarketAnalysisTool() (tool.InvokableTool, error) {
	t := &ClsMarketAnalysisTool{
		Name: clsToolName,
		Desc: clsToolDesc,
	}

	toolInstance, err := utils.InferTool(t.Name, t.Desc, t.Analyze)
	if err != nil {
		return nil, fmt.Errorf("failed to infer cls analysis tool: %w", err)
	}
	return toolInstance, nil
}

// Analyze 获取财联社数据
func (t *ClsMarketAnalysisTool) Analyze(ctx context.Context, request *ClsMarketAnalysisRequest) (*ClsMarketAnalysisResponse, error) {
	// 参数验证
	if request == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}
	if request.Query == "" {
		return nil, fmt.Errorf("query parameter is required")
	}

	g.Log().Infof(ctx, "Fetching CLS data for query: %s", request.Query)

	// 使用并发获取三个数据源（提速约70%）
	g.Log().Infof(ctx, "Fetching CLS data concurrently from 3 sources")

	var (
		depthListData []byte
		newsData      string
		quotationData []byte
		depthErr      error
		newsErr       error
		quotationErr  error
		wg            sync.WaitGroup
	)

	// 1. 并发获取深度文章列表
	wg.Add(1)
	go func() {
		defer wg.Done()
		g.Log().Debugf(ctx, "Fetching CLS depth list")

		depthList, err := spider.GetClsDepthList()
		if err != nil {
			g.Log().Errorf(ctx, "Failed to fetch CLS depth list: %v", err)
			depthErr = err
			return
		}

		// 转换为更易读的格式
		var depthArticles []map[string]interface{}
		for _, article := range depthList {
			depthArticles = append(depthArticles, map[string]interface{}{
				"id":     article.ArticleID,
				"brief":  article.Brief,
				"time":   article.Ctime,
				"source": "财联社深度",
			})
		}

		depthListData, err = json.Marshal(depthArticles)
		if err != nil {
			g.Log().Errorf(ctx, "Failed to marshal depth list: %v", err)
			depthErr = err
			return
		}
		g.Log().Debugf(ctx, "Successfully fetched CLS depth list")
	}()

	// 2. 并发获取电报数据
	wg.Add(1)
	go func() {
		defer wg.Done()
		g.Log().Debugf(ctx, "Fetching CLS telegram data")

		data, err := spider.GetClsNews()
		if err != nil {
			g.Log().Errorf(ctx, "Failed to fetch CLS news data: %v", err)
			newsErr = err
			return
		}
		newsData = data
		g.Log().Debugf(ctx, "Successfully fetched CLS telegram data, length: %d bytes", len(newsData))
	}()

	// 3. 并发获取指数数据
	wg.Add(1)
	go func() {
		defer wg.Done()
		g.Log().Debugf(ctx, "Fetching CLS quotation data")

		quotation, err := spider.GetClsQuotation()
		if err != nil {
			g.Log().Errorf(ctx, "Failed to fetch CLS quotation data: %v", err)
			quotationErr = err
			return
		}

		quotationData, err = json.Marshal(quotation)
		if err != nil {
			g.Log().Errorf(ctx, "Failed to marshal quotation data: %v", err)
			quotationErr = err
			return
		}
		g.Log().Debugf(ctx, "Successfully fetched CLS quotation data")
	}()

	// 等待所有协程完成
	wg.Wait()

	// 检查错误（至少要有一个数据源成功）
	successCount := 0
	if depthErr == nil {
		successCount++
	}
	if newsErr == nil {
		successCount++
	}
	if quotationErr == nil {
		successCount++
	}

	if successCount == 0 {
		return nil, fmt.Errorf("all CLS data sources failed: depth=%v, news=%v, quotation=%v",
			depthErr, newsErr, quotationErr)
	}

	g.Log().Infof(ctx, "Successfully fetched CLS data from %d/3 sources", successCount)

	// 4. 组合所有数据并返回
	result := fmt.Sprintf(`【财联社最新数据】

## 一、指数数据
%s

## 二、电报快讯
%s

## 三、深度文章
%s`, string(quotationData), newsData, string(depthListData))

	return &ClsMarketAnalysisResponse{
		Analysis: result,
	}, nil
}
