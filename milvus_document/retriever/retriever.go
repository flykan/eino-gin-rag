package retrievers

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	milvusretriever "github.com/cloudwego/eino-ext/components/vector/milvus"
	"github.com/cloudwego/eino/components/retriever"

	"github.com/flykan/eino-gin-rag/config"
	"github.com/flykan/eino-gin-rag/milvus_document/embedding"
	milvusclient "github.com/flykan/eino-gin-rag/milvus_document/milvus"
	"github.com/milvus-io/milvus-sdk-go/v2/client"
)

// NewRetriever 创建新的检索器实例
func NewRetriever(ctx context.Context, cfg *config.MilvusConfig) (retriever.Retriever, error) {
	// 获取已初始化的Milvus客户端和嵌入模型
	milvusClient := milvusclient.GetMilvusClient()
	embModel := embedding.GetEmbeddingModel()

	if milvusClient == nil {
		return nil, fmt.Errorf("milvus client is not initialized")
	}

	if embModel == nil {
		return nil, fmt.Errorf("embedding model is not initialized")
	}

	retriever, err := createMilvusRetriever(ctx, cfg, milvusClient, embModel)
	if err != nil {
		return nil, fmt.Errorf("failed to create vector: %w", err)
	}
	return retriever, nil
}

// createMilvusRetriever 创建Milvus检索器
func createMilvusRetriever(ctx context.Context, cfg *config.MilvusConfig,
	milvusClient client.Client, embModel *ark.Embedder) (retriever.Retriever, error) {

	milvusRetriever, err := milvusretriever.NewRetriever(ctx, &milvusretriever.RetrieverConfig{
		Client:       milvusClient,
		Collection:   cfg.Collection,
		Partition:    nil,
		VectorField:  "vector",
		OutputFields: []string{"id", "content", "metadata"},
		TopK:         5,
		Embedding:    embModel,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create milvus vector: %w", err)
	}
	return milvusRetriever, nil
}
