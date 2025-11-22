package main

import (
	"context"
	"log"

	"github.com/cloudwego/eino/callbacks"

	"agent/internal/config"
	"agent/internal/router"

	ccb "github.com/cloudwego/eino-ext/callbacks/cozeloop"
	"github.com/coze-dev/cozeloop-go"
	"github.com/gin-gonic/gin"
)

const (
	devPath  = "./internal/config/config.yaml"
	prodPath = "./internal/config/config.yaml"
)

func main() {
	// 加载配置文件
	if err := config.Load(devPath); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 创建 Gin 引擎
	r := gin.Default()

	// 设置路由
	router.Setup(r)

	// 获取服务器地址
	addr := config.Get().Server.Address
	if addr == "" {
		addr = ":8090"
	}

	// 初始化 CozeLoop
	newCozeloop(config.Get().AI)

	// 启动服务器
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func newCozeloop(aiCfg config.AIConfig) {
	client, err := cozeloop.NewClient(
		cozeloop.WithAPIToken(aiCfg.CozeLoopApiToken),
		cozeloop.WithWorkspaceID(aiCfg.CozeLoopWorkspaceId),
	)
	if err != nil {
		log.Fatalf("Failed to create CozeLoop client: %v", err)
	}
	defer client.Close(context.TODO())
	handler := ccb.NewLoopHandler(client)
	callbacks.AppendGlobalHandlers(handler)
}
