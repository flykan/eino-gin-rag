package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Logger             LogConfig                `mapstructure:"logger"`
	Server             ServerConfig             `mapstructure:"server"`
	Milvus             *MilvusConfig            `mapstructure:"milvus"`
	Doubao             *DoubaoConfig            `yaml:"doubao" binding:"required"`
	Advanced           AdvancedConfig           `yaml:"advanced" binding:"required"`
	Search             SearchConfig             `yaml:"search" binding:"required"`
	Proxy              ProxyConfig              `yaml:"proxy" binding:"required"`
	SuggestedQuestions SuggestedQuestionsConfig `yaml:"suggested_questions" binding:"required"`
}

type LogConfig struct {
	Level string `mapstructure:"level"`
}

type ServerConfig struct {
	Addr string `mapstructure:"addr"`
}

type MilvusConfig struct {
	Host             string `yaml:"host" binding:"required,min=1"`
	Port             int    `yaml:"port" binding:"required,min=1,max=65535"`
	APIKey           string `yaml:"api_key"`
	Username         string `yaml:"username"`
	Password         string `yaml:"password"`
	Database         string `yaml:"database" binding:"required,min=1"`
	Collection       string `yaml:"collection" binding:"required,min=1"`
	Timeout          int    `yaml:"timeout" binding:"required,min=1,max=120"`
	MaxRetries       int    `yaml:"max_retries" binding:"required,min=0,max=10"`
	ConsistencyLevel string `yaml:"consistency_level" binding:"required,oneof=Strong Bounded Session Eventually"`
	VectorField      string `yaml:"vector_field" binding:"required,min=1"`
	VectorDimension  int    `yaml:"vector_dimension" binding:"required,min=1,max=10000"`
	VectorType       string `yaml:"vector_type" binding:"required,oneof=FLOAT_VECTOR BINARY_VECTOR"`
	MetricType       string `yaml:"metric_type" binding:"required,oneof=COSINE IP L2"`
}

// SearchConfig 搜索配置
type SearchConfig struct {
	Enabled    bool   `yaml:"enabled"`
	MaxResults int    `yaml:"max_results" binding:"required,min=1,max=50"`
	Timeout    int    `yaml:"timeout" binding:"required,min=1,max=120"`
	Region     string `yaml:"region" binding:"required,oneof=cn us uk wt-wt"`
}

// SuggestedQuestionsConfig 拓展问题配置
type SuggestedQuestionsConfig struct {
	Enabled bool `yaml:"enabled"`
	Count   int  `yaml:"count" binding:"required,min=1,max=10"`
}

// AdvancedConfig 高级配置
type AdvancedConfig struct {
	ChunkSize    int     `yaml:"chunk_size" binding:"required,min=100,max=10000"`
	ChunkOverlap int     `yaml:"chunk_overlap" binding:"required,min=0,max=5000"`
	MaxTokens    int     `yaml:"max_tokens" binding:"required,min=100,max=10000"`
	Temperature  float64 `yaml:"temperature" binding:"required,min=0,max=2"`
}

// DoubaoConfig Doubao API配置
type DoubaoConfig struct {
	APIKey         string `yaml:"api_key" binding:"required,min=1"`
	EmbeddingModel string `yaml:"embedding_model" binding:"required,min=1"`
	ChatModel      string `yaml:"chat_model" binding:"required,min=1"`
	Timeout        int    `yaml:"timeout" binding:"required,min=1,max=120"`
	MaxRetries     int    `yaml:"max_retries" binding:"required,min=0,max=10"`
}

// ProxyConfig 代理配置
type ProxyConfig struct {
	Enabled    bool   `yaml:"enabled"`
	AutoDetect bool   `yaml:"auto_detect"`
	URL        string `yaml:"url" binding:"omitempty,url"`
}

func NewFromFile(filePath string) (*Config, error) {
	viper.SetConfigFile(filePath)
	viper.SetEnvPrefix("URL_SHORTENER")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
