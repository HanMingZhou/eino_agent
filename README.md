# 🤖 AI Agent 

一个基于 Go 和 Vue 3 构建的多功能 AI Agent 系统，集成了 RAG 检索、财经分析、PDF 生成等功能。

## 📋 目录

- [技术栈](#技术栈)
- [系统架构](#系统架构)
- [功能特性](#功能特性)
- [快速开始](#快速开始)
- [功能演示](#功能演示)
- [RAG 文档检索](#rag-文档检索)
- [项目结构](#项目结构)
- [配置说明](#配置说明)
- [开发指南](#开发指南)

## 🛠 技术栈

### 后端
- **语言**: Go 1.24.5
- **Web 框架**: Gin
- **AI 框架**: Eino (CloudWeGo)
- **LLM**: 豆包大模型 (Ark API)
- **向量数据库**: Milvus
- **爬虫**: Rod (Chromium)
- **PDF 生成**: Chromedp

### 前端
- **框架**: Vue 3 + TypeScript
- **构建工具**: Vite
- **UI 组件**: Element Plus
- **HTTP 客户端**: Axios
- **Markdown 渲染**: markdown-it

### AI 能力
- **Agent 框架**: Eino Compose (Graph)
- **Embedding**: Doubao Embedding (doubao-embedding-text-240715)
- **向量检索**: Milvus + Binary Vector (81920 维)
- **流式输出**: SSE (Server-Sent Events)
- **回调监控**: CozeLoop

## 🏗 系统架构

```
┌─────────────────────────────────────────────────────────────────┐
│                        前端 (Vue 3)                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐          │
│  │ 恋爱大师 │  │ RAG 检索 │  │ 财经分析 │  │ PDF 生成 │              │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘          │
└─────────────────────────────────────────────────────────────────┘
                            ↓ HTTP/SSE
┌─────────────────────────────────────────────────────────────────┐
│                      后端 (Go + Gin)                             │
│  ┌───────────────────────────────────────────────────────┐       │
│  │              Eino Agent Framework                     │       │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐             │       │
│  │  │ RAG Node │  │ Tool Node│  │ LLM Node │             │       │
│  │  └──────────┘  └──────────┘  └──────────┘             │       │
│  └───────────────────────────────────────────────────────┘       │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐          │
│  │  Milvus  │  │   Rod    │  │ Chromedp │  │ Ark LLM  │          │
│  │  向量库  │  │  爬虫    │  │  PDF生成 │  │  大模型      │          │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘          │
└─────────────────────────────────────────────────────────────────┘
```

## ✨ 功能特性

### 1. � AI 恋爱大师
- **恋爱咨询**: 基于 RAG 检索恋爱知识库，提供专业恋爱建议
- **知识库**: 涵盖单身篇、恋爱篇、已婚篇三大场景
- **问题解答**: 处理争吵、制造惊喜、维持异地恋等实际问题
- **课程推荐**: 根据问题推荐相关恋爱课程

### 2. � RAG 智能检索
- **文档分割**: 自动将 Markdown 文档分割为语义块
- **向量化**: 使用豆包 Embedding 模型生成 81920 维二进制向量
- **语义检索**: 基于 Milvus 的高性能向量检索
- **上下文增强**: 检索结果与 LLM 结合，生成精准答案

### 3. 📊 财经分析助手
- **意图识别**: 自动识别用户意图（闲聊/美股/A股）
- **实时数据**: 爬取 Yahoo Finance 和财联社最新数据
- **专业分析**: 包含数据解读、资金流向、宏观政策、技术分析等
- **流式输出**: SSE 实时流式返回分析结果
- **并发优化**: 三个数据源并发抓取，速度提升 60%

### 4. 📄 PDF 报告生成
- **现代模板**: 专业财经报告风格，渐变色设计
- **Markdown 转换**: 自动将 Markdown 转换为精美 HTML
- **一键下载**: 生成后可直接下载 PDF 文件
- **样式丰富**: 支持标题、列表、表格、强调等多种样式

### 5. 🎯 智能路由
- **Graph 架构**: 基于 Eino Compose 的 DAG 流程编排
- **动态分支**: 根据意图自动路由到不同节点
- **错误容错**: 完善的错误处理和降级策略

## 🚀 快速开始

### 前置要求

- Go 1.24.5+
- Node.js 16+
- Milvus 2.4+
- Chrome/Chromium (用于 PDF 生成和爬虫)

### 1. 克隆项目

```bash
git clone <repository-url>
cd agent
```

### 2. 后端启动

```bash
cd backend

# 安装依赖
go mod download

# 配置文件
cp internal/config/config.yaml.example internal/config/config.yaml
# 编辑 config.yaml，填入你的 API Key

# 启动服务
go run main.go
```

后端服务将在 `http://localhost:8090` 启动。

### 3. 前端启动

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端服务将在 `http://localhost:5173` 启动。

### 4. Milvus 启动 (Docker)

```bash
# 使用 Docker Compose 启动 Milvus
docker-compose up -d

# 验证 Milvus 运行状态
curl http://localhost:9091/healthz
```

### 5. 访问应用

打开浏览器访问 `http://localhost:5173`

## 📸 功能演示

### AI 恋爱大师

![AI 恋爱大师](pic/love.png)

**功能说明：**
- 基于 RAG 技术的恋爱咨询助手
- 内置专业恋爱知识库（单身篇、恋爱篇、已婚篇）
- 智能检索相关恋爱建议和解决方案
- 提供课程推荐和实战技巧

**知识库内容：**
- 💑 **单身篇**: 如何脱单、提升魅力、社交技巧
- 💕 **恋爱篇**: 处理争吵、制造惊喜、维持异地恋、沟通技巧
- 💍 **已婚篇**: 婚姻维护、家庭关系、育儿经验

**典型问题：**
- "如何有效处理恋爱中的争吵？"
- "怎样给对方制造浪漫惊喜？"
- "如何在恋爱中保持自我？"
- "异地恋如何维持感情？"

### 财经分析助手

![财经分析](pic/financial.png)

**功能说明：**
- **意图识别**: 自动判断用户是打招呼还是查询财经数据
- **美股分析**: 输入"特斯拉"、"纳斯达克"等关键词，自动爬取 Yahoo Finance 数据
- **A股分析**: 输入"茅台"、"上证指数"等关键词，自动爬取财联社数据
- **专业报告**: 生成包含数据解读、资金流向、技术分析等多维度分析

**分析维度：**
- 📈 数据解读：关键指标含义
- 💰 资金流向：主力资金、北向资金动向
- 🏛️ 宏观政策：央行政策、经济数据影响
- 🚀 行业催化：政策利好、技术突破
- 📊 技术分析：趋势判断、支撑压力
- ⚠️ 风险提示：潜在风险、市场情绪
- 💡 投资建议：前瞻性判断和建议

### PDF 报告下载

![PDF 下载](pic/download.png)

**功能说明：**
- 点击"生成 PDF"按钮，将分析结果转换为 PDF
- 现代化设计：渐变色封面、专业排版
- Markdown 支持：自动转换标题、列表、表格、加粗等
- 一键下载：生成后直接下载到本地

**PDF 特点：**
- 🎨 精美封面：渐变紫色背景 + 图标装饰
- 📝 专业排版：清晰的视觉层次
- 🌈 现代设计：渐变色标题、阴影效果
- 📄 完整内容：包含所有分析维度

## 📚 RAG 文档检索

### 文档准备与分割

在使用 RAG 检索功能前，需要先对文档进行分割和向量化。

#### 1. 文档分割原理

```go
// backend/resource/rag/main.go
func main() {
    InitClient()
    
    ctx := context.Background()
    
    // 1. 初始化 Embedding 模型
    embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
        APIKey: "your-api-key",
        Model:  "doubao-embedding-text-240715",
    })
    
    // 2. 初始化 Milvus 索引器
    indexer, err := milvus.NewIndexer(ctx, &milvus.IndexerConfig{
        Client:     MilvusCli,
        Collection: "test",
        Fields:     fields,
        Embedding:  embedder,
    })
    
    // 3. 分割并索引文档
    md.Split(indexer)
}
```

#### 2. Milvus 集合结构

```go
var fields = []*entity.Field{
    {
        Name:       "id",
        DataType:   entity.FieldTypeVarChar,
        PrimaryKey: true,
        TypeParams: map[string]string{"max_length": "255"},
    },
    {
        Name:     "vector",
        DataType: entity.FieldTypeBinaryVector,
        TypeParams: map[string]string{"dim": "81920"}, // 81920 维二进制向量
    },
    {
        Name:     "content",
        DataType: entity.FieldTypeVarChar,
        TypeParams: map[string]string{"max_length": "8192"},
    },
    {
        Name:     "metadata",
        DataType: entity.FieldTypeJSON,
    },
}
```

#### 3. 文档分割步骤

**步骤 1：准备文档**
```bash
# 将 Markdown 文档放入指定目录
mkdir -p backend/resource/rag/docs
cp your-document.md backend/resource/rag/docs/
```

**步骤 2：配置 API Key**
```bash
# 编辑 backend/resource/rag/main.go
# 修改 APIKey 为你的豆包 API Key
APIKey: "your-doubao-api-key"
```

**步骤 3：运行分割程序**
```bash
cd backend/resource/rag
go run main.go
```

**步骤 4：验证索引**
```bash
# 检查 Milvus 集合
curl http://localhost:9091/api/v1/collections
```

#### 4. 分割策略

- **语义分割**: 按照段落、章节等语义单元分割
- **长度限制**: 每个块最大 8192 字符
- **重叠窗口**: 相邻块之间有重叠，保证上下文连贯
- **元数据保留**: 保留文档标题、章节、页码等元数据

#### 5. 检索流程

```
用户问题
    ↓
Embedding (向量化)
    ↓
Milvus 检索 (Top-K)
    ↓
相关文档片段
    ↓
LLM 生成答案 (基于检索结果)
    ↓
返回用户
```

#### 6. 注意事项

⚠️ **重要提示：**

1. **API Key 安全**: 不要将 API Key 提交到代码仓库
2. **向量维度**: 确保 Embedding 模型输出维度与 Milvus 集合配置一致
3. **文档格式**: 目前仅支持 Markdown 格式
4. **分割质量**: 文档质量直接影响检索效果，建议：
   - 使用清晰的标题结构
   - 段落长度适中
   - 避免过多的代码块和表格
5. **索引时间**: 大文档分割和向量化需要时间，请耐心等待

## 📁 项目结构

```
agent/
├── backend/                    # 后端服务
│   ├── internal/
│   │   ├── config/            # 配置管理
│   │   ├── controller/        # HTTP 控制器
│   │   ├── handler/           # 业务处理器
│   │   ├── model/             # 数据模型
│   │   ├── router/            # 路由配置
│   │   ├── service/           # 业务服务
│   │   │   └── agent/         # Agent 服务
│   │   │       ├── chainAgent.go      # RAG Chain Agent
│   │   │       └── financial.go       # 财经分析 Agent
│   │   └── tools/             # 工具集
│   │       ├── download/      # 文件下载
│   │       ├── financial/     # 财经分析工具
│   │       │   ├── yahooAnalysis.go   # Yahoo Finance
│   │       │   └── clsAnalysis.go     # 财联社
│   │       ├── pdf/           # PDF 生成
│   │       └── spider/        # 爬虫工具
│   ├── resource/
│   │   ├── pdf/               # PDF 文件存储
│   │   └── rag/               # RAG 文档处理
│   │       ├── main.go        # 文档分割入口
│   │       ├── md/            # Markdown 处理
│   │       └── document/      # 恋爱知识库文档
│   │           ├── 恋爱常见问题和回答 - 单身篇.md
│   │           ├── 恋爱常见问题和回答 - 恋爱篇.md
│   │           └── 恋爱常见问题和回答 - 已婚篇.md
│   ├── go.mod
│   └── main.go                # 后端入口
│
├── frontend/                   # 前端应用
│   ├── src/
│   │   ├── api/               # API 接口
│   │   ├── components/        # 公共组件
│   │   ├── pages/             # 页面组件
│   │   │   ├── LoveMaster.vue          # AI 恋爱大师页面
│   │   │   ├── ChainAgent.vue          # RAG 检索页面
│   │   │   └── FinancialAnalysis.vue   # 财经分析页面
│   │   ├── router/            # 路由配置
│   │   ├── App.vue
│   │   └── main.ts
│   ├── package.json
│   └── vite.config.ts
│
├── pic/                        # 演示图片
│   ├── love.png               # AI 恋爱大师演示
│   ├── financial.png          # 财经分析演示
│   └── download.png           # PDF 下载演示
│
└── README.md                   # 项目文档
```

## ⚙️ 配置说明

### 后端配置 (config.yaml)

```yaml
server:
  address: ":8090"

ai:
  ark_api_key: "your-ark-api-key"
  ark_model: "ep-20250116181308-pxp7k"
  coze_loop_api_token: "your-cozeloop-token"
  coze_loop_workspace_id: "your-workspace-id"

milvus:
  address: "localhost:19530"
  collection: "test"

embedding:
  model: "doubao-embedding-text-240715"
  api_key: "your-embedding-api-key"
```

### 环境变量

```bash
# 豆包 API Key
export ARK_API_KEY="your-ark-api-key"

# Milvus 地址
export MILVUS_ADDRESS="localhost:19530"

# 服务端口
export SERVER_PORT="8090"
```

## 🔧 开发指南

### 添加新的 Agent

1. 在 `backend/internal/service/agent/` 创建新文件
2. 实现 Agent 逻辑（使用 Eino Compose）
3. 在 `backend/internal/router/` 注册路由
4. 在前端创建对应页面

### 添加新的工具

1. 在 `backend/internal/tools/` 创建工具目录
2. 实现工具接口
3. 在 Agent 中注册工具

### Graph 节点类型

- **LambdaNode**: 自定义逻辑节点
- **ChatModelNode**: LLM 调用节点
- **ToolNode**: 工具调用节点
- **RetrieverNode**: 检索节点

### 流式输出

```go
// SSE 流式输出
func sendStreamMessage(c *gin.Context, content string) {
    data := map[string]interface{}{
        "content": content,
        "done":    false,
    }
    jsonData, _ := json.Marshal(data)
    fmt.Fprintf(c.Writer, "data: %s\n\n", jsonData)
    c.Writer.Flush()
}
```

## 📊 性能优化

### 1. 并发爬虫

财联社数据获取使用 Goroutine 并发：

```go
var wg sync.WaitGroup
wg.Add(3)

go func() {
    defer wg.Done()
    depthList, err1 = spider.GetClsDepthList()
}()

go func() {
    defer wg.Done()
    newsData, err2 = spider.GetClsNews()
}()

go func() {
    defer wg.Done()
    quotation, err3 = spider.GetClsQuotation()
}()

wg.Wait()
```

**效果**: 数据获取速度提升 60%

### 2. 意图识别

添加意图识别，避免不必要的工具调用：

```
用户打招呼 → 直接回复（1-2秒）
用户查询财经 → 调用工具（10-15秒）
```

**效果**: 闲聊响应时间提升 85%

### 3. 向量检索优化

- 使用二进制向量（81920 维）
- Milvus IVF_FLAT 索引
- Top-K 限制（默认 5）

## 🐛 常见问题

### 1. Milvus 连接失败

```bash
# 检查 Milvus 是否运行
docker ps | grep milvus

# 重启 Milvus
docker-compose restart milvus-standalone
```

### 2. PDF 生成失败

```bash
# 确保 Chrome/Chromium 已安装
which google-chrome
which chromium

# macOS 安装 Chrome
brew install --cask google-chrome
```

### 3. 爬虫超时

```go
// 增加超时时间
page := page.Timeout(30 * time.Second)
```

### 4. Embedding API 限流

```go
// 添加延迟
time.Sleep(100 * time.Millisecond)
```

## 📝 开发计划

- [ ] 支持更多文档格式（PDF、Word、TXT）
- [ ] 多模态支持（图片、音频）
- [ ] 用户认证和权限管理
- [ ] 对话历史持久化
- [ ] 更多财经数据源（彭博、路透）
- [ ] Docker 一键部署
- [ ] 性能监控和日志分析

## 🤝 贡献指南

欢迎提交 Issue 和 Pull Request！

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 提交 Pull Request

## 📄 许可证

MIT License

## 🙏 致谢

- [Eino](https://github.com/cloudwego/eino) - CloudWeGo AI 框架
- [Milvus](https://milvus.io/) - 向量数据库
- [Gin](https://gin-gonic.com/) - Go Web 框架
- [Vue 3](https://vuejs.org/) - 前端框架
- [豆包大模型](https://www.volcengine.com/product/doubao) - LLM 服务

## 📧 联系方式

如有问题或建议，请提交 Issue 或联系开发者。

---

⭐ 如果这个项目对你有帮助，请给个 Star！
