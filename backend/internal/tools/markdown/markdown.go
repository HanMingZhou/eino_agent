package markdown

import (
	"bytes"
	"regexp"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/yuin/goldmark"
)

// ConvertMarkDown 将HTML转换为Markdown
func ConvertMarkDown(html string, removePatterns []string) (string, error) {
	markdown, err := htmltomarkdown.ConvertString(html)
	if err != nil {
		return "", err
	}
	for _, v := range removePatterns {
		re := regexp.MustCompile(v)
		markdown = re.ReplaceAllString(markdown, "")
	}

	return markdown, nil
}

// ConvertHtml 将Markdown转换为HTML
func ConvertHtml(markDown string) (string, error) {
	var buf bytes.Buffer
	err := goldmark.Convert([]byte(markDown), &buf)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}
