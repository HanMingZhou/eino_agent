package pdf

import (
	"context"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
)

type PDFGenerationTool struct {
	Filename string `json:"filename"`
	Content  string `json:"content"`
	Title    string `json:"title,omitempty"`
	Author   string `json:"author,omitempty"`
	Subject  string `json:"subject,omitempty"`
}

func NewPDFGenerationTool() *PDFGenerationTool {
	return &PDFGenerationTool{}
}

func (t *PDFGenerationTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "pdf_generation_tool",
		Desc: "Generate PDF files from HTML content and save to resource/pdf directory",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"filename": {
				Type:     schema.String,
				Desc:     "The filename for the generated PDF (without .pdf extension)",
				Required: true,
			},
			"content": {
				Type:     schema.String,
				Desc:     "The HTML content to be included in the PDF. Plain text will be automatically wrapped in HTML tags.",
				Required: true,
			},
			"title": {
				Type:     schema.String,
				Desc:     "PDF document title (optional)",
				Required: false,
			},
			"author": {
				Type:     schema.String,
				Desc:     "PDF document author (optional)",
				Required: false,
			},
			"subject": {
				Type:     schema.String,
				Desc:     "PDF document subject (optional)",
				Required: false,
			},
		}),
	}, nil
}

func (t *PDFGenerationTool) InvokableRun(ctx context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
	// 1. 反序列化参数
	var req PDFGenerationTool
	err := gjson.DecodeTo([]byte(argumentsInJSON), &req)
	if err != nil {
		return "Error generation PDF: failed to parse arguments: " + err.Error(), nil
	}

	// 2. 参数验证
	if req.Filename == "" {
		return "Error generation PDF: filename cannot be empty", nil
	}

	if req.Content == "" {
		return "Error generation PDF: content cannot be empty", nil
	}

	// 3. 处理文件名
	filename := strings.TrimSpace(req.Filename)
	filename = sanitizeFilename(filename)
	if filename == "" {
		filename = fmt.Sprintf("document_%d", time.Now().Unix())
	}

	// 确保文件名以.pdf结尾
	if !strings.HasSuffix(strings.ToLower(filename), ".pdf") {
		filename += ".pdf"
	}

	// 4. 创建PDF目录
	pdfDir := "resource/pdf"
	err = os.MkdirAll(pdfDir, 0755)
	if err != nil {
		return "Error generation PDF: failed to create PDF directory: " + err.Error(), nil
	}

	// 5. 构建完整文件路径
	filePath := filepath.Join(pdfDir, filename)

	// 检查文件是否已存在，如果存在则添加序号
	originalPath := filePath
	counter := 1
	for {
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			break
		}
		ext := filepath.Ext(originalPath)
		nameWithoutExt := strings.TrimSuffix(filepath.Base(originalPath), ext)
		filePath = filepath.Join(pdfDir, fmt.Sprintf("%s_%d%s", nameWithoutExt, counter, ext))
		counter++
	}

	// 6. 生成PDF
	return generatePDFFromHTML(ctx, req, filePath)
}

// generatePDFFromHTML 使用chromedp从HTML生成PDF
func generatePDFFromHTML(ctx context.Context, req PDFGenerationTool, filePath string) (string, error) {
	// 1. 构建完整的HTML内容
	htmlContent := buildHTMLContent(req)

	// 调试：输出HTML内容长度
	g.Log().Infof(ctx, "Generated HTML content length: %d", len(htmlContent))

	// 2. 创建chromedp上下文
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-background-timer-throttling", true),
		chromedp.Flag("disable-backgrounding-occluded-windows", true),
		chromedp.Flag("disable-renderer-backgrounding", true),
		chromedp.WindowSize(1200, 800),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()

	chromeCtx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// 3. 设置超时
	chromeCtx, cancel = context.WithTimeout(chromeCtx, 30*time.Second)
	defer cancel()

	// 4. 生成PDF
	g.Log().Infof(ctx, "Generating PDF from HTML using Chrome: %s", filePath)

	// 创建临时HTML文件而不是使用data URL
	tempDir := os.TempDir()
	tempHTMLFile := filepath.Join(tempDir, fmt.Sprintf("temp_pdf_%d.html", time.Now().UnixNano()))
	defer os.Remove(tempHTMLFile) // 清理临时文件

	// 写入HTML内容到临时文件
	err := os.WriteFile(tempHTMLFile, []byte(htmlContent), 0644)
	if err != nil {
		return "Error generation PDF: failed to create temporary HTML file: " + err.Error(), nil
	}

	// 使用file:// URL
	fileURL := "file://" + tempHTMLFile

	var pdfBuffer []byte
	err = chromedp.Run(chromeCtx,
		// 导航到临时HTML文件
		chromedp.Navigate(fileURL),
		// 等待页面加载完成
		chromedp.WaitReady("body"),
		// 等待内容渲染
		chromedp.Sleep(3*time.Second),
		// 生成PDF
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			pdfBuffer, _, err = page.PrintToPDF().
				WithPaperWidth(8.27).  // A4宽度（英寸）
				WithPaperHeight(11.7). // A4高度（英寸）
				WithMarginTop(0.5).    // 边距
				WithMarginBottom(0.5).
				WithMarginLeft(0.5).
				WithMarginRight(0.5).
				WithPrintBackground(true).
				WithDisplayHeaderFooter(false).
				WithScale(1.0).
				Do(ctx)
			return err
		}),
	)

	if err != nil {
		g.Log().Errorf(ctx, "Chrome PDF generation error: %v", err)
		return "Error generation PDF: " + err.Error(), nil
	}

	// 检查PDF缓冲区大小
	g.Log().Infof(ctx, "Generated PDF buffer size: %d bytes", len(pdfBuffer))

	if len(pdfBuffer) == 0 {
		return "Error generation PDF: generated PDF is empty", nil
	}

	// 5. 写入PDF文件
	err = os.WriteFile(filePath, pdfBuffer, 0644)
	if err != nil {
		return "Error generation PDF: failed to write PDF file: " + err.Error(), nil
	}

	g.Log().Infof(ctx, "PDF generated successfully from HTML: %s", filepath.Base(filePath))

	// 6. 返回成功信息
	return "PDF generation successfully to " + filePath, nil
}

// buildHTMLContent 构建完整的HTML内容
func buildHTMLContent(req PDFGenerationTool) string {
	// 检查内容是否已经是HTML格式
	content := req.Content
	isHTML := strings.Contains(strings.ToLower(content), "<html") ||
		strings.Contains(strings.ToLower(content), "<!doctype") ||
		strings.Contains(content, "<h1>") ||
		strings.Contains(content, "<h2>") ||
		strings.Contains(content, "<p>") ||
		strings.Contains(content, "<div>")

	// 如果不是HTML格式，将 Markdown 转换为 HTML
	if !isHTML {
		content = convertMarkdownToHTML(content)
	}

	// 构建完整的HTML文档 - 现代财经报告风格
	htmlDoc := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>` + html.EscapeString(req.Title) + `</title>
    <style>
        @page {
            margin: 0;
        }
        
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: "PingFang SC", "Microsoft YaHei", "Hiragino Sans GB", "SimSun", Arial, sans-serif;
            line-height: 1.75;
            color: #1a1a1a;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 0;
            font-size: 14px;
        }
        
        .document {
            max-width: 900px;
            margin: 0 auto;
            background: white;
            box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
        }
        
        /* 封面设计 */
        .cover {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 80px 60px;
            text-align: center;
            color: white;
            position: relative;
            overflow: hidden;
        }
        
        .cover::before {
            content: '';
            position: absolute;
            top: -50%;
            right: -50%;
            width: 200%;
            height: 200%;
            background: radial-gradient(circle, rgba(255,255,255,0.1) 0%, transparent 70%);
            animation: pulse 15s ease-in-out infinite;
        }
        
        @keyframes pulse {
            0%, 100% { transform: scale(1); opacity: 0.5; }
            50% { transform: scale(1.1); opacity: 0.8; }
        }
        
        .cover-title {
            font-size: 42px;
            font-weight: 800;
            margin-bottom: 20px;
            letter-spacing: 2px;
            text-shadow: 2px 2px 4px rgba(0, 0, 0, 0.3);
            position: relative;
            z-index: 1;
        }
        
        .cover-subtitle {
            font-size: 18px;
            font-weight: 300;
            opacity: 0.95;
            margin-bottom: 40px;
            position: relative;
            z-index: 1;
        }
        
        .cover-meta {
            display: inline-block;
            background: rgba(255, 255, 255, 0.2);
            backdrop-filter: blur(10px);
            padding: 20px 40px;
            border-radius: 15px;
            border: 1px solid rgba(255, 255, 255, 0.3);
            position: relative;
            z-index: 1;
        }
        
        .cover-meta-item {
            font-size: 14px;
            margin: 8px 0;
            font-weight: 400;
        }
        
        .cover-icon {
            font-size: 60px;
            margin-bottom: 20px;
            position: relative;
            z-index: 1;
        }
        
        /* 内容区域 */
        .content-wrapper {
            padding: 60px;
            background: white;
        }
        
        .content {
            line-height: 1.9;
            font-size: 15px;
            color: #2d3748;
        }
        
        /* 标题样式 */
        .content h1 {
            font-size: 26px;
            font-weight: 700;
            color: #1a202c;
            margin: 40px 0 25px 0;
            padding-bottom: 12px;
            border-bottom: 3px solid;
            border-image: linear-gradient(90deg, #667eea 0%, #764ba2 100%) 1;
            position: relative;
        }
        
        .content h1::before {
            content: '📊';
            margin-right: 12px;
            font-size: 24px;
        }
        
        .content h2 {
            font-size: 22px;
            font-weight: 600;
            color: #2d3748;
            margin: 35px 0 20px 0;
            padding-left: 20px;
            border-left: 5px solid #667eea;
            background: linear-gradient(90deg, rgba(102, 126, 234, 0.1) 0%, transparent 100%);
            padding: 12px 20px;
            border-radius: 0 8px 8px 0;
        }
        
        .content h3 {
            font-size: 18px;
            font-weight: 600;
            color: #4a5568;
            margin: 25px 0 15px 0;
            padding-left: 15px;
            border-left: 3px solid #a0aec0;
        }
        
        /* 段落样式 */
        .content p {
            margin-bottom: 18px;
            text-align: justify;
            line-height: 2;
        }
        
        /* 列表样式 */
        .content ul, .content ol {
            margin: 15px 0 15px 30px;
            padding-left: 10px;
        }
        
        .content li {
            margin-bottom: 10px;
            line-height: 1.8;
            position: relative;
        }
        
        .content ul li::marker {
            color: #667eea;
            font-size: 1.2em;
        }
        
        /* 强调样式 */
        .content strong {
            font-weight: 700;
            color: #667eea;
            background: linear-gradient(180deg, transparent 60%, rgba(102, 126, 234, 0.2) 60%);
        }
        
        .content em {
            font-style: italic;
            color: #718096;
        }
        
        /* 引用样式 */
        .content blockquote {
            border-left: 5px solid #667eea;
            padding: 20px 25px;
            margin: 25px 0;
            background: linear-gradient(90deg, rgba(102, 126, 234, 0.05) 0%, transparent 100%);
            border-radius: 0 8px 8px 0;
            font-style: italic;
            color: #4a5568;
            position: relative;
        }
        
        .content blockquote::before {
            content: '"';
            font-size: 60px;
            color: rgba(102, 126, 234, 0.2);
            position: absolute;
            top: -10px;
            left: 10px;
            font-family: Georgia, serif;
        }
        
        /* 表格样式 */
        .content table {
            width: 100%;
            border-collapse: separate;
            border-spacing: 0;
            margin: 25px 0;
            border-radius: 8px;
            overflow: hidden;
            box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
        }
        
        .content th {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 15px;
            text-align: left;
            font-weight: 600;
            font-size: 14px;
        }
        
        .content td {
            padding: 12px 15px;
            border-bottom: 1px solid #e2e8f0;
            color: #4a5568;
        }
        
        .content tr:nth-child(even) {
            background-color: #f7fafc;
        }
        
        .content tr:hover {
            background-color: rgba(102, 126, 234, 0.05);
        }
        
        /* 页脚 */
        .footer {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 30px 60px;
            text-align: center;
            color: white;
        }
        
        .footer-content {
            font-size: 12px;
            opacity: 0.9;
            line-height: 1.8;
        }
        
        .footer-divider {
            width: 60px;
            height: 2px;
            background: white;
            margin: 15px auto;
            opacity: 0.5;
        }
        
        /* 水印效果 */
        .watermark {
            position: fixed;
            top: 50%;
            left: 50%;
            transform: translate(-50%, -50%) rotate(-45deg);
            font-size: 80px;
            color: rgba(102, 126, 234, 0.03);
            font-weight: 900;
            pointer-events: none;
            z-index: 0;
            white-space: nowrap;
        }
    </style>
</head>
<body>
    <div class="document">
        <!-- 封面 -->
        <div class="cover">
            <div class="cover-icon">📈</div>
            <div class="cover-title">` + html.EscapeString(req.Title) + `</div>
            <div class="cover-subtitle">AI 智能财经分析报告</div>
            <div class="cover-meta">`

	if req.Author != "" {
		htmlDoc += `<div class="cover-meta-item">📝 ` + html.EscapeString(req.Author) + `</div>`
	}
	if req.Subject != "" {
		htmlDoc += `<div class="cover-meta-item">🏷️ ` + html.EscapeString(req.Subject) + `</div>`
	}

	htmlDoc += `<div class="cover-meta-item">🕐 ` + time.Now().Format("2006年01月02日 15:04") + `</div>
            </div>
        </div>
        
        <!-- 内容区域 -->
        <div class="content-wrapper">
            <div class="content">
                ` + content + `
            </div>
        </div>
        
        <!-- 页脚 -->
        <div class="footer">
            <div class="footer-content">
                <div>AI 财经分析助手 · 智能生成报告</div>
                <div class="footer-divider"></div>
                <div>本报告由人工智能生成，仅供参考，不构成投资建议</div>
            </div>
        </div>
    </div>
</body>
</html>`

	return htmlDoc
}

// convertMarkdownToHTML 将 Markdown 转换为 HTML
func convertMarkdownToHTML(markdown string) string {
	lines := strings.Split(markdown, "\n")
	var htmlLines []string
	inList := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// 空行
		if trimmed == "" {
			if inList {
				htmlLines = append(htmlLines, "</ul>")
				inList = false
			}
			htmlLines = append(htmlLines, "<br>")
			continue
		}

		// 标题处理
		if strings.HasPrefix(trimmed, "### ") {
			if inList {
				htmlLines = append(htmlLines, "</ul>")
				inList = false
			}
			content := strings.TrimPrefix(trimmed, "### ")
			htmlLines = append(htmlLines, "<h3>"+html.EscapeString(content)+"</h3>")
			continue
		}
		if strings.HasPrefix(trimmed, "## ") {
			if inList {
				htmlLines = append(htmlLines, "</ul>")
				inList = false
			}
			content := strings.TrimPrefix(trimmed, "## ")
			htmlLines = append(htmlLines, "<h2>"+html.EscapeString(content)+"</h2>")
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			if inList {
				htmlLines = append(htmlLines, "</ul>")
				inList = false
			}
			content := strings.TrimPrefix(trimmed, "# ")
			htmlLines = append(htmlLines, "<h1>"+html.EscapeString(content)+"</h1>")
			continue
		}

		// 列表处理
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			if !inList {
				htmlLines = append(htmlLines, "<ul>")
				inList = true
			}
			content := strings.TrimPrefix(strings.TrimPrefix(trimmed, "- "), "* ")
			content = processInlineMarkdown(content)
			htmlLines = append(htmlLines, "<li>"+content+"</li>")
			continue
		}

		// 普通段落
		if inList {
			htmlLines = append(htmlLines, "</ul>")
			inList = false
		}
		content := processInlineMarkdown(trimmed)
		htmlLines = append(htmlLines, "<p>"+content+"</p>")
	}

	// 关闭未闭合的列表
	if inList {
		htmlLines = append(htmlLines, "</ul>")
	}

	return strings.Join(htmlLines, "\n")
}

// processInlineMarkdown 处理行内 Markdown 语法
func processInlineMarkdown(text string) string {
	// 处理 **加粗** （必须在转义前处理）
	for {
		start := strings.Index(text, "**")
		if start == -1 {
			break
		}
		end := strings.Index(text[start+2:], "**")
		if end == -1 {
			break
		}
		end += start + 2
		content := html.EscapeString(text[start+2 : end])
		text = text[:start] + "<strong>" + content + "</strong>" + text[end+2:]
	}

	// 处理 *斜体* （单个星号，避免与加粗冲突）
	i := 0
	for i < len(text) {
		if text[i] == '*' {
			// 确保不是 ** 的一部分
			if (i > 0 && text[i-1] == '*') || (i < len(text)-1 && text[i+1] == '*') {
				i++
				continue
			}
			// 查找配对的 *
			end := -1
			for j := i + 1; j < len(text); j++ {
				if text[j] == '*' {
					// 确保不是 ** 的一部分
					if (j > 0 && text[j-1] == '*') || (j < len(text)-1 && text[j+1] == '*') {
						continue
					}
					end = j
					break
				}
			}
			if end != -1 {
				content := html.EscapeString(text[i+1 : end])
				text = text[:i] + "<em>" + content + "</em>" + text[end+1:]
				i += len("<em>" + content + "</em>")
			} else {
				i++
			}
		} else {
			i++
		}
	}

	// 转义剩余的 HTML 特殊字符（但保留我们添加的标签）
	// 由于我们已经在处理 Markdown 时转义了内容，这里只需要转义标签外的内容
	return text
}

// sanitizeFilename 清理文件名中的不安全字符
func sanitizeFilename(filename string) string {
	// 移除或替换不安全的字符
	unsafe := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"}
	for _, char := range unsafe {
		filename = strings.ReplaceAll(filename, char, "_")
	}

	// 移除前后空格和点
	filename = strings.Trim(filename, " .")

	return filename
}
