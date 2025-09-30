package embedding

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/flykan/eino-gin-rag/config"
)

var EmbModel *ark.Embedder

// InitEmbeddingModel 初始化嵌入模型
func InitEmbeddingModel(cfg *config.DoubaoConfig) error {
	embModel, err := ark.NewEmbedder(context.Background(), &ark.EmbeddingConfig{
		APIKey: cfg.APIKey,
		Model:  cfg.EmbeddingModel,
	})
	if err != nil {
		return fmt.Errorf("failed to create embedding model: %w", err)
	}
	EmbModel = embModel
	return nil
}

// GetEmbeddingModel 获取嵌入模型实例
func GetEmbeddingModel() *ark.Embedder {
	return EmbModel
}
