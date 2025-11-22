package spider

import (
	"log"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/devices"
	"github.com/go-rod/rod/lib/proto"
)

// NewBrowser 创建新的浏览器实例
func NewBrowser() *Browser {
	browser := rod.New().MustConnect()
	result := &Browser{
		beginTime: time.Now().Unix(),
		browser:   browser,
	}
	return result
}

// Browser 浏览器封装
type Browser struct {
	beginTime int64
	browser   *rod.Browser
	imageDir  string
	proxyAddr string
	userDir   string
}

// Close 关闭浏览器
func (b *Browser) Close() {
	log.Printf("Browser close userDir %v, proxyAddr %v", b.userDir, b.proxyAddr)
	b.browser.MustClose()
}

// HijackRequests 劫持请求，阻止图片加载以提升性能
func (b *Browser) HijackRequests() {
	req := b.browser.HijackRequests()
	req.MustAdd("*", func(ctx *rod.Hijack) {
		if ctx.Request.Type() == proto.NetworkResourceTypeImage {
			ctx.Response.Fail(proto.NetworkErrorReasonBlockedByClient)
			return
		}
		ctx.ContinueRequest(&proto.FetchContinueRequest{})
	})
	go func() {
		req.Run()
		log.Println("Browser HijackRequests 结束")
	}()
}

// NewMobilePage 创建移动端页面
func (b *Browser) NewMobilePage() *Page {
	page := b.browser.MustPage().Timeout(time.Minute * 10)
	page.MustEmulate(devices.IPhoneX)
	return &Page{
		Page:    page,
		browser: b,
	}
}

// NewPage 创建桌面端页面
func (b *Browser) NewPage() *Page {
	page := b.browser.MustPage().Timeout(time.Minute * 10)
	return &Page{
		Page:    page,
		browser: b,
	}
}

// Page 页面封装
type Page struct {
	*rod.Page
	browser *Browser
}
