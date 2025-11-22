package md

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/cloudwego/eino-ext/components/document/transformer/splitter/markdown"
	"github.com/cloudwego/eino-ext/components/indexer/milvus"
	"github.com/cloudwego/eino/schema"
)

// 恋爱知识库文档列表
var loveDocuments = []string{
	"/Users/jerrytom/go/src/eino_agent/backend/internal/tools/rag/document/知识库.md",
}

// Split 切分并索引所有恋爱知识库文档
func Split(indexer *milvus.Indexer) {
	ctx := context.Background()

	// 初始化 Markdown 分割器
	splitter, err := markdown.NewHeaderSplitter(ctx, &markdown.HeaderConfig{
		Headers: map[string]string{
			"#":    "h1", // 一级标题
			"##":   "h2", // 二级标题
			"###":  "h3", // 三级标题
			"####": "h4", // 四级标题
		},
		TrimHeaders: false, // 保留标题内容
	})
	if err != nil {
		log.Fatalf("Failed to create markdown splitter: %v", err)
	}

	// 处理每个文档
	for _, docPath := range loveDocuments {
		log.Printf("Processing document: %s", docPath)

		// 读取文档内容
		content, err := os.ReadFile(docPath)
		if err != nil {
			log.Printf("Failed to read document %s: %v", docPath, err)
			continue
		}

		// 提取文件名作为文档ID前缀
		fileName := filepath.Base(docPath)
		docID := fileName[:len(fileName)-3] // 移除 .md 后缀

		// 创建文档对象
		docs := []*schema.Document{
			{
				ID:      docID,
				Content: string(content),
				MetaData: map[string]any{
					"source":   docPath,
					"category": extractCategory(fileName),
				},
			},
		}

		// 执行文档切分
		results, err := splitter.Transform(ctx, docs)
		if err != nil {
			log.Printf("Failed to split document %s: %v", docPath, err)
			continue
		}

		// 为每个切分片段生成唯一ID
		for i, doc := range results {
			doc.ID = fmt.Sprintf("%s_chunk_%d", docID, i)
			// 添加额外的元数据
			if doc.MetaData == nil {
				doc.MetaData = make(map[string]any)
			}
			doc.MetaData["chunk_index"] = i
			doc.MetaData["total_chunks"] = len(results)
		}

		log.Printf("Document %s split into %d chunks", fileName, len(results))

		// 打印切分结果（可选，用于调试）
		for i, doc := range results {
			log.Printf("  Chunk %d/%d (ID: %s)", i+1, len(results), doc.ID)
			log.Printf("    Content preview: %s...", truncateString(doc.Content, 100))
			log.Printf("    Metadata: %v", doc.MetaData)
		}

		// 将切分后的文档存储到向量数据库
		ids, err := indexer.Store(ctx, results)
		if err != nil {
			log.Printf("Failed to store document %s: %v", docPath, err)
			continue
		}

		log.Printf("Successfully stored %d chunks with IDs: %v", len(ids), ids)
	}

	log.Println("All documents processed successfully!")
}

// extractCategory 从文件名中提取分类信息
func extractCategory(fileName string) string {
	if contains(fileName, "单身篇") {
		return "single"
	} else if contains(fileName, "恋爱篇") {
		return "dating"
	} else if contains(fileName, "已婚篇") {
		return "married"
	}
	return "unknown"
}

// contains 检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			findSubstring(s, substr)))
}

// findSubstring 查找子串
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// truncateString 截断字符串到指定长度
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
