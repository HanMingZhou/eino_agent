package config

import (
	"log"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

var (
	cfg     *Config
	cfgLock sync.RWMutex
	v       *viper.Viper
)

// Config 应用配置
type Config struct {
	Server ServerConfig `mapstructure:"server"`
	AI     AIConfig     `mapstructure:"ai"`
	DB     DBConfig     `mapstructure:"db"`
	Redis  RedisConfig  `mapstructure:"redis"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Address string `mapstructure:"address"`
}

// AIConfig AI 配置
type AIConfig struct {
	ArkAPIKey           string  `mapstructure:"arkApiKey"`
	ArkModel            string  `mapstructure:"arkModel"`
	ArkEmbeddingModel   string  `mapstructure:"arkEmbeddingModel"`
	MilvusAddr          string  `mapstructure:"milvusAddr"`
	MilvusCollection    string  `mapstructure:"milvusCollection"`
	SearchAPIKey        string  `mapstructure:"searchApiKey"`
	PexelsAPIKey        string  `mapstructure:"pexelsApiKey"`
	MCPAPIKey           string  `mapstructure:"mcpApiKey"`
	TopK                int     `mapstructure:"topK"`
	ScoreThreshold      float64 `mapstructure:"scoreThreshold"`
	CozeLoopWorkspaceId string  `mapstructure:"cozeloopWorkspaceId"`
	CozeLoopApiToken    string  `mapstructure:"cozeloopApiToken"`
}

// DBConfig 数据库配置
type DBConfig struct {
	DNS         string `mapstructure:"dns"`
	Role        string `mapstructure:"role"`
	Debug       bool   `mapstructure:"debug"`
	Prefix      string `mapstructure:"prefix"`
	DryRun      bool   `mapstructure:"dryRun"`
	Charset     string `mapstructure:"charset"`
	Protocol    string `mapstructure:"protocol"`
	MaxIdle     int    `mapstructure:"maxIdle"`
	MaxOpen     int    `mapstructure:"maxOpen"`
	MaxLifetime string `mapstructure:"maxLifetime"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	DNS         string `mapstructure:"dns"`
	DB          int    `mapstructure:"db"`
	MaxIdle     int    `mapstructure:"maxIdle"`
	MaxOpen     int    `mapstructure:"maxOpen"`
	MaxLifetime string `mapstructure:"maxLifetime"`
	Password    string `mapstructure:"password"`
}

// Load 加载配置文件并启用热加载
func Load(path string) error {
	v = viper.New()

	// 设置配置文件路径和名称
	dir := filepath.Dir(path)
	filename := filepath.Base(path)
	ext := filepath.Ext(filename)
	name := filename[:len(filename)-len(ext)]

	v.SetConfigName(name)
	v.SetConfigType(ext[1:]) // 去掉点号
	v.AddConfigPath(dir)

	// 读取配置文件
	if err := v.ReadInConfig(); err != nil {
		return err
	}

	// 初始化配置
	cfg = &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return err
	}

	// 监听配置文件变化
	v.WatchConfig()
	v.OnConfigChange(func(e fsnotify.Event) {
		log.Printf("🔄 配置文件已更改: %s", e.Name)

		// 重新解析配置
		newCfg := &Config{}
		if err := v.Unmarshal(newCfg); err != nil {
			log.Printf("❌ 配置文件解析失败: %v", err)
			return
		}

		// 使用写锁更新配置
		cfgLock.Lock()
		cfg = newCfg
		cfgLock.Unlock()

		log.Printf("✅ 配置已热加载成功！")
	})

	log.Printf("✅ 配置文件加载成功: %s", v.ConfigFileUsed())
	log.Printf("🔥 配置热加载已启用，修改配置文件将自动生效")

	return nil
}

// Get 获取配置（线程安全）
func Get() *Config {
	cfgLock.RLock()
	defer cfgLock.RUnlock()
	return cfg
}

// GetViper 获取 Viper 实例
func GetViper() *viper.Viper {
	return v
}
