package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/DotNetAge/gorag-server/internal/config"
	"go.uber.org/zap"
)

// Indexer 索引服务
type Indexer struct {
	config *config.IndexingConfig
	logger *zap.Logger
	
	// TODO: 集成 gorag SDK
	// engine *rag.Engine
	mu sync.RWMutex
}

// NewIndexer 创建索引服务
func NewIndexer(cfg *config.IndexingConfig, logger *zap.Logger) (*Indexer, error) {
	return &Indexer{
		config: cfg,
		logger: logger,
	}, nil
}

// Start 启动索引服务
func (idx *Indexer) Start(ctx context.Context) error {
	idx.logger.Info("Starting indexer...")
	
	// TODO: 初始化 gorag 引擎
	// engine, err := rag.NewEngine(...)
	// if err != nil {
	//     return err
	// }
	// idx.engine = engine
	
	idx.logger.Info("Indexer started")
	return nil
}

// Shutdown 关闭索引服务
func (idx *Indexer) Shutdown(ctx context.Context) error {
	idx.logger.Info("Shutting down indexer...")
	
	// TODO: 关闭 gorag 引擎
	// if idx.engine != nil {
	//     idx.engine.Close()
	// }
	
	idx.logger.Info("Indexer stopped")
	return nil
}

// IndexFile 索引单个文件
func (idx *Indexer) IndexFile(ctx context.Context, path string, collection string) (int, error) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	
	idx.logger.Info("Indexing file", zap.String("path", path))
	
	// 检查文件是否存在
	info, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("failed to access file: %w", err)
	}
	
	if info.IsDir() {
		return 0, fmt.Errorf("path is a directory, use IndexDirectory instead")
	}
	
	// TODO: 使用 gorag SDK 实际索引
	// chunks, err := idx.engine.IndexFile(ctx, path)
	// if err != nil {
	//     return 0, err
	// }
	
	idx.logger.Info("File indexed successfully", 
		zap.String("path", path),
		zap.Int("chunks", 0)) // placeholder
	
	return 0, nil // placeholder
}

// IndexDirectory 索引目录
func (idx *Indexer) IndexDirectory(ctx context.Context, dirPath string, recursive bool, patterns []string, collection string) (int, int, error) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	
	idx.logger.Info("Indexing directory",
		zap.String("path", dirPath),
		zap.Bool("recursive", recursive),
		zap.Strings("patterns", patterns))
	
	var totalFiles, totalChunks int
	
	// 遍历目录
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if info.IsDir() {
			// 如果不是递归模式，跳过子目录
			if !recursive && path != dirPath {
				return filepath.SkipDir
			}
			return nil
		}
		
		// 检查文件匹配
		matched := false
		for _, pattern := range patterns {
			if matched, _ = filepath.Match(pattern, info.Name()); matched {
				break
			}
		}
		
		if matched {
			chunks, err := idx.IndexFile(ctx, path, collection)
			if err != nil {
				idx.logger.Warn("Failed to index file",
					zap.String("path", path),
					zap.Error(err))
				return nil // 继续处理其他文件
			}
			
			totalFiles++
			totalChunks += chunks
		}
		
		return nil
	})
	
	if err != nil {
		return 0, 0, fmt.Errorf("failed to walk directory: %w", err)
	}
	
	idx.logger.Info("Directory indexed successfully",
		zap.Int("files", totalFiles),
		zap.Int("chunks", totalChunks))
	
	return totalFiles, totalChunks, nil
}

// GetStats 获取统计信息
func (idx *Indexer) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"total_documents": 0, // TODO: 从 gorag 引擎获取
		"total_chunks":    0,
		"collections":     []string{"default"},
	}
}
