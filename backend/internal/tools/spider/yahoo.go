package spider

import (
	"agent/internal/tools/markdown"
	"errors"
	"fmt"
	"time"

	"github.com/go-rod/rod"
)

// scrollToBottomJS 滚动到页面底部的JS脚本
var scrollToBottomJS = `
() => {
    const height = Math.max(
        document.body.scrollHeight,
        document.documentElement.scrollHeight,
        document.body.offsetHeight,
        document.documentElement.offsetHeight
    );
    window.scrollTo(0, height);
    return height;
}
`

// autoScroll 自动滚动页面（优化版本）
// 这里只负责向下滚动若干次，不再依赖高度变化判断是否结束，
// 避免在页面超时时因为 MustEval 触发 panic。
func autoScroll(page *rod.Page, maxCount int) {
	for i := 0; i < maxCount; i++ {
		// 执行滚动脚本，忽略返回值，只关心是否报错
		if _, err := page.Eval(scrollToBottomJS); err != nil {
			// 遇到 context deadline exceeded 或其它错误时，直接停止滚动
			fmt.Println("autoScroll eval error:", err)
			break
		}

		// 简单等待一小会儿让新内容渲染
		time.Sleep(500 * time.Millisecond)
	}
}

// GetYahooNews 获取雅虎财经新闻数据（修复版）
func GetYahooNewsV2() (result string, e error) {
	browser := NewBrowser()
	// 建议使用 NewPage 而不是 NewMobilePage，除非你非常确定必须用移动端布局
	// 桌面端布局通常 CSS 类名更稳定
	page := browser.NewPage()
	defer page.Close()
	defer browser.Close()

	// 1. 设置总超时上下文（增加到 90 秒，给足够的时间）
	pageCtx := page.Timeout(90 * time.Second)

	// 2. 导航
	err := pageCtx.Navigate("https://finance.yahoo.com/")
	if err != nil {
		return "", fmt.Errorf("failed to navigate: %w", err)
	}

	// 3. 处理 Cookie 弹窗（给一个短超时，避免卡太久）
	cookieCtx := pageCtx.Timeout(3 * time.Second)
	cookieCtx.Race().
		ElementR("button", "Accept all").MustHandle(func(e *rod.Element) { e.MustClick() }).
		ElementR("button", "Maybe later").MustHandle(func(e *rod.Element) { e.MustClick() }).
		Element("[name='agree']").MustHandle(func(e *rod.Element) { e.MustClick() }).
		Do()

	// 4. 等待加载（不用 WaitLoad，直接等待关键元素出现）
	// WaitLoad 会等所有资源加载完，太慢了
	time.Sleep(2 * time.Second) // 简单等待 2 秒让页面初始化

	// 5. 滚动（增加次数，加载更多内容）
	autoScroll(pageCtx, 3) // 滚动 3 次，加载更多新闻

	// 5. 获取 Quote 数据 (给 Race 单独设一个短超时，避免吃掉全局 45s)
	var quoteData string
	shortCtx := pageCtx.Timeout(5 * time.Second) // 只给 5 秒查找 Trending
	quoteElement, err := shortCtx.Race().
		Element("[data-module='Trending']").
		Element(".trending-list").
		ElementR("h3", "Trending"). // 文本定位通常最稳
		ElementR("section", "Market").
		Do()

	if err != nil {
		// 5 秒内没找到也不要 panic，给个空数据即可
		fmt.Println("Warning: Trending section not found:", err)
		quoteData = "No Trending Data"
	} else {
		// 尝试获取父容器 HTML，这样能拿全数据
		// 如果 quoteElement 只是个标题 h3，可能需要 .Parent()
		// 这里先直接取，视具体选中的元素而定
		quoteData, _ = quoteElement.HTML()
	}

	// 6. 获取页面主体内容（更全面的方式）
	var allContent string

	// 方案A：抓取整个主内容区域
	shortCtx2 := pageCtx.Timeout(5 * time.Second)
	mainElement, err := shortCtx2.Race().
		Element("#nimbus-app").
		Element("main").
		Element("body").
		Do()

	if err == nil {
		allContent, _ = mainElement.Text()
	} else {
		// 方案B：如果主区域找不到，尝试分块抓取
		var bodydata, newsData, analysisData string

		// Market Summary
		if elem, err := pageCtx.Timeout(3 * time.Second).Element("[data-module='MarketSummary']"); err == nil {
			bodydata, _ = elem.Text()
		}

		// Latest News
		if elem, err := pageCtx.Timeout(3*time.Second).ElementR("section", "Latest"); err == nil {
			newsData, _ = elem.Text()
		}

		// 其他可见内容
		if elem, err := pageCtx.Timeout(3 * time.Second).Element("article"); err == nil {
			analysisData, _ = elem.Text()
		}

		allContent = bodydata + "\n" + newsData + "\n" + analysisData
	}

	if len(allContent) < 100 {
		return "", errors.New("content too short, possible anti-bot block")
	}

	imgPattern := `!\[.*?\]\(.*?\)|<img.*?>`
	linkPattern := `\(https:\/\/.*?\)`
	qdata, err := markdown.ConvertMarkDown(quoteData, []string{imgPattern, linkPattern})
	if err != nil {
		qdata = quoteData // 转换失败就用原始数据
	}

	result = qdata + "\n\n" + allContent
	return
}

// GetYahooNews 获取雅虎财经新闻数据（优化版本）
func GetYahooNews() (result string, e error) {
	browser := NewBrowser()
	page := browser.NewMobilePage()
	defer page.Close()
	defer browser.Close()

	// 设置页面超时
	page.Timeout(30 * time.Second)

	err := page.Navigate("https://finance.yahoo.com/")
	if err != nil {
		return "", fmt.Errorf("failed to navigate to Yahoo Finance: %w", err)
	}

	// 替换 MustWaitLoad() 为更精确的等待策略
	// 只等待关键元素出现，而不是整个页面加载完成
	_, err = page.Element("#nimbus-app")
	if err != nil {
		// 如果关键元素没找到，等待一下再试
		time.Sleep(2 * time.Second)
		_, err = page.Element("#nimbus-app")
		if err != nil {
			return "", fmt.Errorf("failed to find main app element: %w", err)
		}
	}

	time.Sleep(500 * time.Millisecond) // 让内容稍微加载一下
	autoScroll(page.Page, 4)           // 从8次减少到4次
	time.Sleep(1 * time.Second)        // 从2秒减少到1秒

	// 使用更简单快速的选择器
	var quoteData, bodydata string
	// 元素查找用一个短超时（比如 3 秒）
	shortPage := page.Timeout(30 * time.Second)

	// 尝试多种选择器策略，从简单到复杂
	quoteElement, err := shortPage.Element("[data-module='Trending']")
	if err != nil {
		quoteElement, err = shortPage.Element(".trending-list")
		if err != nil {
			quoteElement, err = shortPage.ElementR("ul", "Most Active")
			if err != nil {
				quoteElement, err = shortPage.ElementX("//ul[contains(@class, 'list')]")
				if err != nil {
					// 这里不要再死等，直接放弃这个模块，返回一个可控的错误 / 空数据
					return "", fmt.Errorf("failed to find quote element with all strategies: %w", err)
				}
			}
		}
	}

	quoteData, err = quoteElement.HTML()
	if err != nil {
		return "", fmt.Errorf("failed to get quote HTML: %w", err)
	}

	// 对body内容也使用更简单的选择器
	bodyElement, err := page.Element("[data-module='MarketSummary']")
	if err != nil {
		// 备选方案：查找包含市场数据的div
		bodyElement, err = page.ElementR("div", "Market Summary")
		if err != nil {
			// 最后备选：获取主要内容区域
			bodyElement, err = page.Element("main")
			if err != nil {
				return "", fmt.Errorf("failed to find body element with all strategies: %w", err)
			}
		}
	}

	bodydata, err = bodyElement.Text()
	if err != nil {
		return "", fmt.Errorf("failed to get body text: %w", err)
	}

	imgPattern := `!\[.*?\]\(.*?\)|<img.*?>`
	linkPattern := `\(https:\/\/.*?\)`
	if len(bodydata) < 500 {
		e = errors.New("抓取数据长度小于 500")
		return
	}

	qdata, err := markdown.ConvertMarkDown(quoteData, []string{imgPattern, linkPattern})
	if err != nil {
		e = err
		return
	}
	result = qdata + "\n" + bodydata
	return
}
