package spider

import (
	"agent/internal/tools/markdown"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// ClsDepthArticle 财联社深度文章
type ClsDepthArticle struct {
	ArticleID int    `json:"id"`
	Brief     string `json:"brief"`
	Ctime     int    `json:"ctime"`
}

// ClsDepthArticleExt 扩展的深度文章信息
type ClsDepthArticleExt struct {
	Brief    string `json:"brief"`
	URL      string `json:"url"`
	Datetime string `json:"datetime"`
}

// GetClsNews 获取财联社首页电报数据
func GetClsNews() (result string, e error) {
	browser := NewBrowser()
	page := browser.NewMobilePage()
	defer page.Close()
	defer browser.Close()

	page.Navigate("https://m.cls.cn/")
	time.Sleep(3 * time.Second)
	autoScroll(page.Page, 8)
	time.Sleep(3 * time.Second)
	htmldata := page.MustElementX(`//*[@id="__next"]/div/div/div[3]/div/div`).MustHTML()

	// 删除特定的图片链接
	pattern := `!\[\]\(https://cdnjs\.cailianpress\.com/images/msite/(comment_btn\.png|index_calendar\.png)\)[0-9]*`
	return markdown.ConvertMarkDown(htmldata, []string{pattern})
}

// GetClsDepthList 获取财联社深度列表
func GetClsDepthList() (result []ClsDepthArticle, e error) {
	browser := NewBrowser()
	page := browser.NewPage()
	page.Page.MustSetExtraHeaders("referer", "https://www.cls.cn")
	defer page.Close()
	defer browser.Close()

	req := page.HijackRequests()
	var mutex sync.Mutex
	req.Add("https://www.cls.cn/v3/depth/home/assembled/1000?*", proto.NetworkResourceTypeXHR, func(ctx *rod.Hijack) {
		var data struct {
			Errno int `json:"errno"`
			Data  struct {
				DepthList  []ClsDepthArticle `json:"depth_list"`
				TopArticle []ClsDepthArticle `json:"top_article"`
			} `json:"data"`
		}
		ctx.MustLoadResponse()
		body := []byte(ctx.Response.Body())
		if err := json.Unmarshal(body, &data); err != nil {
			return
		}

		mutex.Lock()
		result = append(result, data.Data.TopArticle...)
		result = append(result, data.Data.DepthList...)
		mutex.Unlock()
	})
	req.Add("https://www.cls.cn/v3/depth/list/1000?*", proto.NetworkResourceTypeXHR, func(ctx *rod.Hijack) {
		var data struct {
			Errno int               `json:"errno"`
			Data  []ClsDepthArticle `json:"data"`
		}
		ctx.MustLoadResponse()
		body := []byte(ctx.Response.Body())
		if err := json.Unmarshal(body, &data); err != nil {
			return
		}

		mutex.Lock()
		result = append(result, data.Data...)
		mutex.Unlock()
	})
	go req.Run()

	// 设置页面超时
	pageCtx := page.Timeout(60 * time.Second)

	err := pageCtx.Navigate("https://www.cls.cn/depth?id=1000")
	if err != nil {
		return nil, fmt.Errorf("failed to navigate: %w", err)
	}

	// 等待页面初始化（不用 MustWaitLoad）
	time.Sleep(3 * time.Second)

	// 滚动页面触发懒加载（财联社主要通过 XHR 请求获取数据）
	autoScroll(pageCtx, 3) // 滚动3次

	// 等待 XHR 请求完成，让 Hijack 捕获数据
	time.Sleep(5 * time.Second)
	return
}

// GetClsQuotation 获取财联社指数
func GetClsQuotation() (result []any, e error) {
	browser := NewBrowser()
	page := browser.NewPage()
	defer page.Close()
	defer browser.Close()

	req := page.HijackRequests()
	var mutex sync.Mutex
	ok := false
	req.Add("https://x-quote.cls.cn/quote/index/home?*", proto.NetworkResourceTypeXHR, func(ctx *rod.Hijack) {
		var data struct {
			Code int `json:"code"`
			Data struct {
				List []any `json:"index_quote"`
			} `json:"data"`
		}
		ctx.MustLoadResponse()
		body := []byte(ctx.Response.Body())
		if err := json.Unmarshal(body, &data); err != nil {
			return
		}

		mutex.Lock()
		result = data.Data.List
		ok = true
		mutex.Unlock()
	})
	go req.Run()

	// 设置页面超时和请求头
	pageCtx := page.Timeout(30 * time.Second)
	pageCtx.MustSetExtraHeaders("referer", "https://www.cls.cn/finance")

	err := pageCtx.Navigate("https://www.cls.cn/quotation")
	if err != nil {
		return nil, fmt.Errorf("failed to navigate: %w", err)
	}

	// 简单等待，不用 MustWaitLoad
	time.Sleep(2 * time.Second)

	for i := 0; i < 10; i++ {
		time.Sleep(1 * time.Second)
		over := false
		mutex.Lock()
		over = ok
		mutex.Unlock()

		if over {
			break
		}
	}

	if !ok {
		e = errors.New("获取指数数据超时")
	}
	return
}

// GetSearchPage 搜索财联社电报
func GetSearchPage(keyword string) (result string, e error) {
	browser := NewBrowser()
	defer browser.Close()
	page := browser.NewPage()
	defer page.Close()

	page.Navigate(fmt.Sprintf("https://www.cls.cn/searchPage?keyword=%s&type=telegram", keyword))
	time.Sleep(5 * time.Second)
	body, e := page.MustElementX(`//*[@id="__next"]/div/div[2]/div[1]/div[3]/div[1]`).HTML()
	if e != nil {
		return
	}

	// 删除特定的图片链接
	pattern := `!\[.*?\]\(.*?\)|<img.*?>`
	data, e := markdown.ConvertMarkDown(body, []string{pattern})
	if e != nil {
		return
	}
	result = strings.ReplaceAll(data, "(/detail/", "(https://www.cls.cn/detail/")
	return
}

// GetDetail 获取财联社详情
func GetDetail(url string) (result string, e error) {
	browser := NewBrowser()
	defer browser.Close()
	page := browser.NewPage()
	defer page.Close()

	page.Navigate(url)
	time.Sleep(5 * time.Second)

	body, e := page.MustElementX(`//*[@id="__next"]/div/div[2]/div[2]/div[1]`).HTML()
	if e != nil {
		return
	}

	// 删除特定的图片链接
	pattern := `!\[.*?\]\(.*?\)|<img.*?>`
	time.Sleep(1 * time.Second)
	data, e := markdown.ConvertMarkDown(body, []string{pattern})
	if e != nil {
		return
	}
	result = strings.ReplaceAll(data, "(/detail/", "(https://www.cls.cn/detail/")
	return
}
