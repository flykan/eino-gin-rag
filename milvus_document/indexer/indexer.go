package indexers

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/schema"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	milvusindexer "github.com/cloudwego/eino-ext/components/indexer/milvus"
	"github.com/cloudwego/eino/components/indexer"
	"github.com/flykan/eino-gin-rag/config"
	"github.com/flykan/eino-gin-rag/milvus_document/embedding"
	milvusclient "github.com/flykan/eino-gin-rag/milvus_document/milvus"
	"github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

// NewIndexer 创建新的索引器实例
func NewIndexer(ctx context.Context, cfg *config.MilvusConfig) (indexer.Indexer, error) {
	// 获取已初始化的Milvus客户端和嵌入模型
	milvusClient := milvusclient.GetMilvusClient()
	embModel := embedding.GetEmbeddingModel()

	if milvusClient == nil {
		return nil, fmt.Errorf("milvus client is not initialized")
	}

	if embModel == nil {
		return nil, fmt.Errorf("embedding model is not initialized")
	}

	indexer, err := createMilvusIndexer(ctx, cfg, milvusClient, embModel)
	if err != nil {
		return nil, fmt.Errorf("failed to create indexer: %w", err)
	}
	return indexer, nil
}

func createMilvusIndexer(ctx context.Context, cfg *config.MilvusConfig,
	milvusClient client.Client, embModel *ark.Embedder) (indexer.Indexer, error) {

	fields := buildIndexerFields()

	milvusIndexer, err := milvusindexer.NewIndexer(ctx, &milvusindexer.IndexerConfig{
		Client:            milvusClient,
		Collection:        cfg.Collection,
		Embedding:         embModel,
		MetricType:        milvusindexer.MetricType(entity.COSINE),
		DocumentConverter: customDocumentConverter,
		Fields:            fields,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create milvus indexer: %w", err)
	}
	return milvusIndexer, nil
}

// buildIndexerFields 构建索引器字段定义
func buildIndexerFields() []*entity.Field {
	return []*entity.Field{
		{
			Name:       "id",
			DataType:   entity.FieldTypeVarChar,
			PrimaryKey: true,
			AutoID:     false,
			TypeParams: map[string]string{"max_length": "256"},
		},
		{
			Name:       "content",
			DataType:   entity.FieldTypeVarChar,
			TypeParams: map[string]string{"max_length": "65535"},
		},
		{
			Name:     "metadata",
			DataType: entity.FieldTypeJSON,
		},
		{
			Name:       "vector",
			DataType:   entity.FieldTypeFloatVector,
			TypeParams: map[string]string{"dim": "2560"},
		},
	}
}

// customDocumentConverter 自定义文档转换器，确保向量类型正确
// 扩展支持原始文档信息的存储，将原始文档元数据整合到主集合的metadata字段中
func customDocumentConverter(ctx context.Context, docs []*schema.Document, vectors [][]float64) ([]any, error) {
	// 验证文档与向量数量的一致性
	if len(docs) != len(vectors) {
		return nil, fmt.Errorf("文档数量 (%d) 与向量数量 (%d) 不匹配", len(docs), len(vectors))
	}

	rows := make([]any, len(docs))
	for i, doc := range docs {
		// 验证并修复文档元数据
		if doc.MetaData == nil {
			log.Printf("Warning: Document %s has nil metadata, creating empty metadata", doc.ID)
			doc.MetaData = make(map[string]any)
		}

		// 确保原始文档ID存在,确保文档有original_document_id，扩展支持原始文档信息
		if doc.MetaData == nil {
			doc.MetaData = make(map[string]any)
		}

		originalDocID, exists := doc.MetaData["original_document_id"]
		if !exists || originalDocID == nil || originalDocID == "" {
			doc.MetaData["original_document_id"] = doc.ID
		}

		// 确保向量类型为 []float32 - Milvus FLOAT_VECTOR 要求
		vector := make([]float32, len(vectors[i]))
		for j, v := range vectors[i] {
			vector[j] = float32(v)
		}

		// 构建行数据
		row := map[string]any{
			"id":       doc.ID,
			"content":  doc.Content,
			"metadata": doc.MetaData,
			"vector":   vector,
		}
		rows[i] = row
	}

	return rows, nil
}
