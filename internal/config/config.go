package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config is the top-level server configuration
type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	VectorStore VectorStoreConfig `mapstructure:"vectorstore"`
	Embedding  EmbeddingConfig  `mapstructure:"embedding"`
	LLM        LLMConfig        `mapstructure:"llm"`
	Parsers    ParsersConfig    `mapstructure:"parsers"`
	Indexing   IndexingConfig   `mapstructure:"indexing"`
	Logging    LoggingConfig    `mapstructure:"logging"`
	Monitoring MonitoringConfig `mapstructure:"monitoring"`
}

type ServerConfig struct {
	HTTP      HTTPConfig      `mapstructure:"http"`
	GRPC      GRPCConfig      `mapstructure:"grpc"`
	CORS      CORSConfig      `mapstructure:"cors"`
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`
}

type HTTPConfig struct {
	Port     int    `mapstructure:"port"`
	Timeout  int    `mapstructure:"timeout"`
	CertFile string `mapstructure:"cert_file"`
	KeyFile  string `mapstructure:"key_file"`
}

type GRPCConfig struct {
	Port           int `mapstructure:"port"`
	MaxRecvMsgSize int `mapstructure:"max_recv_msg_size"`
}

type CORSConfig struct {
	Enabled          bool     `mapstructure:"enabled"`
	AllowOrigins     []string `mapstructure:"allow_origins"`
	AllowMethods     []string `mapstructure:"allow_methods"`
	AllowHeaders     []string `mapstructure:"allow_headers"`
	AllowCredentials bool     `mapstructure:"allow_credentials"`
}

type RateLimitConfig struct {
	Enabled bool `mapstructure:"enabled"`
	RPS     int  `mapstructure:"rps"`
	Burst   int  `mapstructure:"burst"`
}

type VectorStoreConfig struct {
	Type     string         `mapstructure:"type"`
	Qdrant   QdrantConfig   `mapstructure:"qdrant"`
	Milvus   MilvusConfig   `mapstructure:"milvus"`
	Weaviate WeaviateConfig `mapstructure:"weaviate"`
	Pinecone PineconeConfig `mapstructure:"pinecone"`
}

type QdrantConfig struct {
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	APIKey     string `mapstructure:"api_key"`
	Collection string `mapstructure:"collection"`
	HTTPS      bool   `mapstructure:"https"`
}

type MilvusConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

type WeaviateConfig struct {
	Host   string `mapstructure:"host"`
	Scheme string `mapstructure:"scheme"`
	APIKey string `mapstructure:"api_key"`
}

type PineconeConfig struct {
	APIKey      string `mapstructure:"api_key"`
	Environment string `mapstructure:"environment"`
	ProjectName string `mapstructure:"project_name"`
}

type EmbeddingConfig struct {
	Provider  string `mapstructure:"provider"`
	Model     string `mapstructure:"model"`
	APIKey    string `mapstructure:"api_key"`
	BaseURL   string `mapstructure:"base_url"`
	Dimension int    `mapstructure:"dimension"`
}

type LLMConfig struct {
	Provider    string  `mapstructure:"provider"`
	Model       string  `mapstructure:"model"`
	APIKey      string  `mapstructure:"api_key"`
	BaseURL     string  `mapstructure:"base_url"`
	Temperature float64 `mapstructure:"temperature"`
	MaxTokens   int     `mapstructure:"max_tokens"`
}

type ParsersConfig struct {
	Enabled   []string `mapstructure:"enabled"`
	Disabled  []string `mapstructure:"disabled"`
	PluginDir string   `mapstructure:"plugin_dir"`
}

type WatchDir struct {
	Path      string   `mapstructure:"path"`
	Recursive bool     `mapstructure:"recursive"`
	Patterns  []string `mapstructure:"patterns"`
	Exclude   []string `mapstructure:"exclude"`
}

type IndexingConfig struct {
	WatchDirs        []WatchDir    `mapstructure:"watch_dirs"`
	DebounceInterval time.Duration `mapstructure:"debounce_interval"`
	BatchSize        int           `mapstructure:"batch_size"`
	Concurrency      int           `mapstructure:"concurrency"`
	ChunkSize        int           `mapstructure:"chunk_size"`
	ChunkOverlap     int           `mapstructure:"chunk_overlap"`
}

type LoggingConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Output     string `mapstructure:"output"`
	FilePath   string `mapstructure:"filepath"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

type MonitoringConfig struct {
	Prometheus PrometheusConfig `mapstructure:"prometheus"`
	Tracing    TracingConfig    `mapstructure:"tracing"`
}

type PrometheusConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Port    int    `mapstructure:"port"`
	Path    string `mapstructure:"path"`
}

type TracingConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Endpoint string `mapstructure:"endpoint"`
	Service  string `mapstructure:"service"`
}

// Load loads configuration from a YAML file with environment variable expansion
func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	// Environment variable overrides
	v.SetEnvPrefix("GORAG")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Expand environment variables in sensitive fields
	cfg.Embedding.APIKey = os.ExpandEnv(cfg.Embedding.APIKey)
	cfg.LLM.APIKey = os.ExpandEnv(cfg.LLM.APIKey)
	cfg.VectorStore.Qdrant.APIKey = os.ExpandEnv(cfg.VectorStore.Qdrant.APIKey)
	cfg.VectorStore.Weaviate.APIKey = os.ExpandEnv(cfg.VectorStore.Weaviate.APIKey)
	cfg.VectorStore.Pinecone.APIKey = os.ExpandEnv(cfg.VectorStore.Pinecone.APIKey)

	// Apply defaults
	if cfg.Server.HTTP.Port == 0 {
		cfg.Server.HTTP.Port = 8080
	}
	if cfg.Server.GRPC.Port == 0 {
		cfg.Server.GRPC.Port = 50051
	}
	if cfg.Server.HTTP.Timeout == 0 {
		cfg.Server.HTTP.Timeout = 30
	}

	return &cfg, nil
}
