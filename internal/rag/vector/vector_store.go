package vector

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/indexer"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/flykan/eino-gin-rag/config"
	indexers "github.com/flykan/eino-gin-rag/milvus_document/indexer"
	retrievers "github.com/flykan/eino-gin-rag/milvus_document/retriever"
	"github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

type VectorStore struct {
	embeddingModel embedding.Embedder
	indexer        indexer.Indexer
	retriever      retriever.Retriever
	milvusClient   client.Client
	collection     string
	cfg            *config.Config
}

// NewVectorStore 创建向量存储实例，使用简化的单集合架构
func NewVectorStore(cfg *config.Config, milvusClient client.Client, embModel *ark.Embedder) (*VectorStore, error) {
	ctx := context.Background()

	// 创建Indexer
	milvusIndexer, err := indexers.NewIndexer(ctx, cfg.Milvus)
	if err != nil {
		return nil, err
	}

	// 创建Retriever
	milvusRetriever, err := retrievers.NewRetriever(ctx, cfg.Milvus)
	if err != nil {
		return nil, err
	}

	// 5. 组装VectorStore实例
	vs := &VectorStore{
		embeddingModel: embModel,
		indexer:        milvusIndexer,
		retriever:      milvusRetriever,
		milvusClient:   milvusClient,
		collection:     cfg.Milvus.Collection,
		cfg:            cfg,
	}

	// 6. 确保主集合已加载到内存
	err = vs.ensureCollectionLoaded(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load collection: %w", err)
	}
	return vs, nil
}

// ensureCollectionLoaded 确保集合已加载到内存
func (vs *VectorStore) ensureCollectionLoaded(ctx context.Context) error {
	state, err := vs.milvusClient.GetLoadState(ctx, vs.collection, nil)
	if err != nil {
		log.Printf("警告：无法获取Collection加载状态: %v", err)
		return nil // 不阻止查询，让查询自己处理
	}

	log.Printf("Collection %s 加载状态: %v", vs.collection, state)
	if state == entity.LoadStateNotLoad {
		log.Printf("尝试加载Collection: %s", vs.collection)
		if loadErr := vs.milvusClient.LoadCollection(ctx, vs.collection, false); loadErr != nil {
			log.Printf("警告：加载Collection失败: %v", loadErr)
		} else {
			log.Printf("成功加载Collection: %s", vs.collection)
		}
	}
	return nil
}
