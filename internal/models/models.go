package models

import "time"

// 向量类型常量 - 与Milvus向量类型保持一致
const (
	VectorTypeFloat  = "FLOAT_VECTOR"  // 浮点向量类型 ([]float32)
	VectorTypeBinary = "BINARY_VECTOR" // 二进制向量类型 ([]byte)
)

// 度量类型常量 - Milvus支持的相似度度量方式
const (
	MetricTypeCosine = "COSINE" // 余弦相似度，适用于语义搜索
	MetricTypeL2     = "L2"     // 欧几里得距离
	MetricTypeIP     = "IP"     // 内积距离
)

// VectorConfig 向量配置信息
type VectorConfig struct {
	Dimension  int    `json:"dimension"`   // 向量维度
	VectorType string `json:"vector_type"` // 向量类型：FLOAT_VECTOR 或 BINARY_VECTOR
	MetricType string `json:"metric_type"` // 度量类型：COSINE, L2, IP
}

// DefaultVectorConfig 返回默认的向量配置（适用于Doubao embedding）
func DefaultVectorConfig() VectorConfig {
	return VectorConfig{
		Dimension:  2560,             // Doubao embedding模型的默认维度
		VectorType: VectorTypeFloat,  // 使用浮点向量
		MetricType: MetricTypeCosine, // 使用余弦相似度，适合语义搜索
	}
}

// Document 表示知识库中的文档
// 注意：向量由embedding模型动态生成，不存储在此结构中
// 原始文档信息现在整合到metadata字段中，包含：
// - original_document_id: 原始文档ID
// - filename: 原始文件名
// - file_size: 文件大小
// - file_type: 文件类型
// - upload_time: 上传时间
// - cos_bucket, cos_key, cos_url: COS存储信息（可选）
// - md5: 文件MD5哈希（可选）
type Document struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	// @example map[string]interface{}{"source":"upload","category":"technical","original_document_id":"doc_123456","filename":"重要报告.pdf","file_size":1024768}
	Metadata  map[string]any `json:"metadata"` // 扩展支持原始文档信息
	CreatedAt time.Time      `json:"created_at"`
	// 移除Embedding字段：向量由embedding模型在运行时动态生成，避免数据不一致
}

// EnrichDocumentWithOriginalInfo 将原始文档信息添加到文档metadata中
func (d *Document) EnrichDocumentWithOriginalInfo(originalDoc OriginalDocument) {
	if d.Metadata == nil {
		d.Metadata = make(map[string]any)
	}

	// 添加原始文档核心信息
	d.Metadata["original_document_id"] = originalDoc.ID
	d.Metadata["filename"] = originalDoc.FileName
	d.Metadata["file_size"] = originalDoc.FileSize
	d.Metadata["file_type"] = originalDoc.FileType
	d.Metadata["upload_time"] = originalDoc.UploadedAt
	d.Metadata["chunk_count"] = originalDoc.ChunkCount
	d.Metadata["status"] = originalDoc.Status

	// 添加COS存储信息（如果有）
	if originalDoc.COSBucket != "" {
		d.Metadata["cos_bucket"] = originalDoc.COSBucket
	}
	if originalDoc.COSKey != "" {
		d.Metadata["cos_key"] = originalDoc.COSKey
	}
	if originalDoc.COSUrl != "" {
		d.Metadata["cos_url"] = originalDoc.COSUrl
	}

	// 添加MD5哈希（如果有）
	if originalDoc.MD5 != "" {
		d.Metadata["md5"] = originalDoc.MD5
	}

	// 合并原始文档的额外元数据
	if originalDoc.Metadata != nil {
		for k, v := range originalDoc.Metadata {
			// 避免覆盖已有的核心字段
			if _, exists := d.Metadata[k]; !exists {
				d.Metadata[k] = v
			}
		}
	}
}

// GetOriginalDocumentID 从metadata中获取原始文档ID
func (d *Document) GetOriginalDocumentID() string {
	if d.Metadata == nil {
		return ""
	}
	if id, ok := d.Metadata["original_document_id"].(string); ok {
		return id
	}
	return ""
}

// GetFilename 从metadata中获取原始文件名
func (d *Document) GetFilename() string {
	if d.Metadata == nil {
		return ""
	}
	if filename, ok := d.Metadata["filename"].(string); ok {
		return filename
	}
	return ""
}

// GetFileSize 从metadata中获取文件大小
func (d *Document) GetFileSize() int64 {
	if d.Metadata == nil {
		return 0
	}
	if size, ok := d.Metadata["file_size"].(int64); ok {
		return size
	}
	// 处理可能的类型转换问题
	if size, ok := d.Metadata["file_size"].(float64); ok {
		return int64(size)
	}
	return 0
}

// ChatRequest 聊天请求
// @Description AI对话的请求参数
type ChatRequest struct {
	// 用户的查询问题，必填
	Query string `json:"query" binding:"required" example:"什么是人工智能？"`
	// 会话ID，用于标识对话会话，可选
	SessionID string `json:"session_id,omitempty" example:"session_123456"`
	// 检索文档数量，默认为5，可选
	TopK int `json:"top_k,omitempty" example:"5"`
}

// ChatResponse 聊天响应
// @Description AI对话的响应结果
type ChatResponse struct {
	// AI生成的回答内容
	Answer string `json:"answer" example:"人工智能（AI）是一种模拟人类智能的技术..."`
	// 相关的参考来源，可选
	Sources []Source `json:"sources,omitempty"`
	// 会话ID，用于标识对话会话，可选
	SessionID string `json:"session_id,omitempty" example:"session_123456"`
	// 系统推荐的拓展问题，帮助用户进一步探索相关主题
	SuggestedQuestions []string `json:"suggested_questions,omitempty" example:"[\"人工智能有哪些主要应用领域？\"，\"机器学习和深度学习有什么区别？\"，\"AI技术的发展趋势是什么？\"]"`
}

// Source 引用来源
// @Description AI回答的参考来源信息
type Source struct {
	// 来源文档的内容片段
	Content string `json:"content" example:"人工智能的定义包括机器学习、深度学习等技术..."`
	// 相似度评分，范围0-1，越高表示越相关
	Score float64 `json:"score" example:"0.95"`
	// 来源文档的唯一标识
	DocumentID string `json:"document_id" example:"doc_ai_intro_001"`
}

// SearchResult DuckDuckGo 搜索结果
// @Description 网络搜索的结果信息
type SearchResult struct {
	// 搜索结果的标题
	Title string `json:"title" example:"人工智能技术发展现状"`
	// 搜索结果的URL
	URL string `json:"url" example:"https://example.com/ai-development"`
	// 搜索结果的摘要或描述
	Snippet string `json:"snippet" example:"人工智能技术在过去十年中取得了显著进展..."`
}

// CombinedContext 合并的上下文信息
// @Description 包含文档检索和网络搜索结果的合并上下文
type CombinedContext struct {
	// 文档检索结果
	DocumentSources []Source `json:"document_sources,omitempty"`
	// 网络搜索结果
	WebSources []SearchResult `json:"web_sources,omitempty"`
	// 原始查询
	Query string `json:"query" example:"什么是人工智能？"`
}

// OriginalDocument 表示用户上传的原始文档的元数据
// 区别于 Document（文档分块），OriginalDocument 代表用户实际上传的文件
type OriginalDocument struct {
	// 原始文档的唯一标识符，作为主键
	ID string `json:"id" milvus:"name:id,primary_key" example:"doc_123456"`
	// 原始文件名
	FileName string `json:"filename" milvus:"name:filename" example:"重要报告.pdf"`
	// 文件大小（字节）
	FileSize int64 `json:"file_size" milvus:"name:file_size" example:"1024768"`
	// 文件类型（扩展名，如 .pdf, .txt）
	FileType string `json:"file_type" milvus:"name:file_type" example:".pdf"`
	// 该文档被分割成的分块数量
	ChunkCount int `json:"chunk_count" milvus:"name:chunk_count" example:"17"`
	// 文档上传时间
	UploadedAt time.Time `json:"uploaded_at" milvus:"name:uploaded_at" example:"2023-12-01T10:00:00Z"`
	// 处理状态：processing（处理中）, completed（完成）, failed（失败）
	Status string `json:"status" milvus:"name:status" example:"completed"`

	// 腾讯云COS相关字段（预留，用于后续Phase 2）
	COSBucket string `json:"cos_bucket,omitempty" milvus:"name:cos_bucket" example:"rag-documents"`
	COSKey    string `json:"cos_key,omitempty" milvus:"name:cos_key" example:"uploads/doc_123456.pdf"`
	COSUrl    string `json:"cos_url,omitempty" milvus:"name:cos_url" example:"https://rag-documents.cos.ap-beijing.myqcloud.com/uploads/doc_123456.pdf"`

	// 文件MD5哈希（用于去重和完整性验证）
	MD5 string `json:"md5,omitempty" milvus:"name:md5" example:"a1b2c3d4e5f6g7h8i9j0"`
	// 额外的元数据信息
	// @example map[string]interface{}{"upload_time":"2023-12-01T10:00:00Z","processed_by":"system"}
	Metadata map[string]any `json:"metadata,omitempty" milvus:"name:metadata"`
}
