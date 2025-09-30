package milvus

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/flykan/eino-gin-rag/config"
	"github.com/milvus-io/milvus-sdk-go/v2/client"
)

var MilvusCli client.Client

// InitMilvusClient 初始化Milvus客户端
func InitMilvusClient(cfg *config.MilvusConfig) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Timeout)*time.Second)
	defer cancel()

	client, err := client.NewClient(ctx, client.Config{
		Address: fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
	})
	if err != nil {
		return fmt.Errorf("failed to create milvus client: %w", err)
	}
	MilvusCli = client

	log.Printf("Milvus client initialized successfully for %s:%d", cfg.Host, cfg.Port)
	return nil
}

// GetMilvusClient 获取Milvus客户端实例
func GetMilvusClient() client.Client {
	return MilvusCli
}
