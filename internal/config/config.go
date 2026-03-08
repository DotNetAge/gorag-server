package config
package config

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/viper"
)

// Config 服务器配置
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	VectorStore VectorStoreConfig `mapstructure:"vectorstore"`
	Embedding EmbeddingConfig `mapstructure:"embedding"`
	LLM       LLMConfig       `mapstructure:"llm"`
	Parsers   ParsersConfig   `mapstructure:"parsers"`
	Indexing  IndexingConfig  `mapstructure:"indexing"`
	Logging   LoggingConfig   `mapstructure:"logging"`
	Monitoring MonitoringConfig `mapstructure:"monitoring"`
}

// ServerConfig HTTP/gRPC 服务器配置
type ServerConfig struct {
	HTTP   HTTPConfig   `mapstructure:"http"`
	GRPC   GRPCConfig   `mapstructure:"grpc"`
	CORS   CORSConfig   `mapstructure:"cors"`
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`
}

// HTTPConfig HTTP 服务器配置
type HTTPConfig struct {
	Port    int    `mapstructure:"port"`
	Timeout int    `mapstructure:"timeout"`
	CertFile string `mapstructure:"cert_file"`
	KeyFile  string `mapstructure:"key_file"`
}

// GRPCConfig gRPC 服务器配置
type GRPCConfig struct {
	Port     int    `mapstructure:"port"`
	MaxRecvMsgSize int `mapstructure:"max_recv_msg_size"`
}

// CORSConfig CORS 配置
type CORSConfig struct {
	Enabled          bool     `mapstructure:"enabled"`
	AllowOrigins     []string `mapstructure:"allow_origins"`
	AllowMethods     []string `mapstructure:"allow_methods"`
	AllowHeaders     []string `mapstructure:"allow_headers"`
	AllowCredentials bool     `mapstructure:"allow_credentials"`
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	RPS     int    `mapstructure:"rps"` // 每秒请求数
	Burst   int    `mapstructure:"burst"`
}

// VectorStoreConfig 向量存储配置
type VectorStoreConfig struct {
	Type      string            `mapstructure:"type"` // qdrant, milvus, weaviate, pinecone, memory
	Qdrant    QdrantConfig      `mapstructure:"qdrant"`
	Milvus    MilvusConfig      `mapstructure:"milvus"`
	Weaviate  WeaviateConfig    `mapstructure:"weaviate"`
	Pinecone  PineconeConfig    `mapstructure:"pinecone"`
	Memory    MemoryConfig      `mapstructure:"memory"`
}

// QdrantConfig Qdrant 配置
type QdrantConfig struct {
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	APIKey     string `mapstructure:"api_key"`
	Collection string `mapstructure:"collection"`
	HTTPS      bool   `mapstructure:"https"`
}

// MilvusConfig Milvus 配置
type MilvusConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

// WeaviateConfig Weaviate 配置
type WeaviateConfig struct {
	Host       string `mapstructure:"host"`
	Scheme     string `mapstructure:"scheme"`
	APIKey     string `mapstructure:"api_key"`
}

// PineconeConfig Pinecone 配置
type PineconeConfig struct {
	APIKey      string `mapstructure:"api_key"`
	Environment string `mapstructure:"environment"`
	ProjectName string `mapstructure:"project_name"`
}

// MemoryConfig 内存存储配置
type MemoryConfig struct {
	MaxSize int `mapstructure:"max_size"`
}

// EmbeddingConfig 嵌入模型配置
type EmbeddingConfig struct {
	Provider string `mapstructure:"provider"` // openai, ollama, cohere, voyage
	Model    string `mapstructure:"model"`
	APIKey   string `mapstructure:"api_key"`
	BaseURL  string `mapstructure:"base_url"`
}

// LLMConfig 大语言模型配置
type LLMConfig struct {
	Provider string `mapstructure:"provider"` // openai, anthropic, ollama, azure
	Model    string `mapstructure:"model"`
	APIKey   string `mapstructure:"api_key"`
	BaseURL  string `mapstructure:"base_url"`
	Temperature float64 `mapstructure:"temperature"`
	MaxTokens   int     `mapstructure:"max_tokens"`
}

// ParsersConfig 解析器配置
type ParsersConfig struct {
	Enabled   []string `mapstructure:"enabled"`
	Disabled  []string `mapstructure:"disabled"`
	PluginDir string   `mapstructure:"plugin_dir"`
}

// IndexingConfig 索引配置
type IndexingConfig struct {
	WatchDirs      []WatchDirConfig `mapstructure:"watch_dirs"`
	DebounceInterval time.Duration    `mapstructure:"debounce_interval"`
	BatchSize        int              `mapstructure:"batch_size"`
	Concurrency      int              `mapstructure:"concurrency"`
	ChunkSize        int              `mapstructure:"chunk_size"`
	ChunkOverlap     int              `mapstructure:"chunk_overlap"`
}

// WatchDirConfig 监控目录配置
type WatchDirConfig struct {
	Path      string   `mapstructure:"path"`
	Recursive bool     `mapstructure:"recursive"`
	Patterns  []string `mapstructure:"patterns"`
	Exclude   []string `mapstructure:"exclude"`
}

// LoggingConfig 日志配置
type LoggingConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"` // json, text
	Output     string `mapstructure:"output"` // stdout, file
	Filepath   string `mapstructure:"filepath"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

// MonitoringConfig 监控配置
type MonitoringConfig struct {
	Prometheus PrometheusConfig `mapstructure:"prometheus"`
	Tracing    TracingConfig    `mapstructure:"tracing"`
}

// PrometheusConfig Prometheus 配置
type PrometheusConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Port    int    `mapstructure:"port"`
	Path    string `mapstructure:"path"`
}

// TracingConfig 链路追踪配置
type TracingConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Endpoint string `mapstructure:"endpoint"`
	Service  string `mapstructure:"service"`
}

// Load 加载配置文件
func Load(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// 设置默认值
	setDefaults(&config)

	// 验证配置
	if err := validate(&config); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &config, nil
}

// setDefaults 设置默认值
func setDefaults(cfg *Config) {
	// HTTP 默认值
	if cfg.Server.HTTP.Port == 0 {
		cfg.Server.HTTP.Port = 8080
	}
	if cfg.Server.HTTP.Timeout == 0 {
		cfg.Server.HTTP.Timeout = 30
	}

	// gRPC 默认值
	if cfg.Server.GRPC.Port == 0 {
		cfg.Server.GRPC.Port = 50051
	}

	// CORS 默认值
	if !cfg.Server.CORS.Enabled {
		cfg.Server.CORS.Enabled = true
		cfg.Server.CORS.AllowOrigins = []string{"*"}
		cfg.Server.CORS.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
		cfg.Server.CORS.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	}

	// 限流默认值
	if cfg.Server.RateLimit.RPS == 0 {
		cfg.Server.RateLimit.RPS = 100
	}
	if cfg.Server.RateLimit.Burst == 0 {
		cfg.Server.RateLimit.Burst = 200
	}

	// 向量存储默认值
	if cfg.VectorStore.Type == "" {
		cfg.VectorStore.Type = "qdrant"
	}
	if cfg.VectorStore.Qdrant.Host == "" {
		cfg.VectorStore.Qdrant.Host = "localhost"
	}
	if cfg.VectorStore.Qdrant.Port == 0 {
		cfg.VectorStore.Qdrant.Port = 6333
	}
	if cfg.VectorStore.Qdrant.Collection == "" {
		cfg.VectorStore.Qdrant.Collection = "gorag"
	}

	// 索引默认值
	if cfg.Indexing.DebounceInterval == 0 {
		cfg.Indexing.DebounceInterval = 2 * time.Second
	}
	if cfg.Indexing.BatchSize == 0 {
		cfg.Indexing.BatchSize = 10
	}
	if cfg.Indexing.Concurrency == 0 {
		cfg.Indexing.Concurrency = 4
	}
	if cfg.Indexing.ChunkSize == 0 {
		cfg.Indexing.ChunkSize = 1000
	}
	if cfg.Indexing.ChunkOverlap == 0 {
		cfg.Indexing.ChunkOverlap = 100
	}

	// 日志默认值
	if cfg.Logging.Level == "" {
		cfg.Logging.Level = "info"
	}
	if cfg.Logging.Format == "" {
		cfg.Logging.Format = "json"
	}
	if cfg.Logging.Output == "" {
		cfg.Logging.Output = "stdout"
	}

	// 监控默认值
	if cfg.Monitoring.Prometheus.Enabled {
		if cfg.Monitoring.Prometheus.Port == 0 {
			cfg.Monitoring.Prometheus.Port = 9090
		}
		if cfg.Monitoring.Prometheus.Path == "" {
			cfg.Monitoring.Prometheus.Path = "/metrics"
		}
	}
}

// validate 验证配置
func validate(cfg *Config) error {
	// 验证 HTTP 端口
	if cfg.Server.HTTP.Port < 1 || cfg.Server.HTTP.Port > 65535 {
		return fmt.Errorf("invalid HTTP port: %d", cfg.Server.HTTP.Port)
	}

	// 验证 gRPC 端口
	if cfg.Server.GRPC.Port < 1 || cfg.Server.GRPC.Port > 65535 {
		return fmt.Errorf("invalid gRPC port: %d", cfg.Server.GRPC.Port)
	}

	// 验证向量存储类型
	validTypes := map[string]bool{
		"qdrant": true, "milvus": true, "weaviate": true,
		"pinecone": true, "memory": true,
	}
	if !validTypes[cfg.VectorStore.Type] {
		return fmt.Errorf("invalid vector store type: %s", cfg.VectorStore.Type)
	}

	// 验证并发数
	if cfg.Indexing.Concurrency < 1 {
		return fmt.Errorf("invalid concurrency: %d", cfg.Indexing.Concurrency)
	}

	return nil
}

// GetEnv 获取环境变量，带默认值
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
