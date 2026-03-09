package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/DotNetAge/gorag/core"
	"github.com/spf13/cobra"
)

var (
	indexRecursive  bool
	indexPatterns   []string
	indexCollection string
)

var indexCmd = &cobra.Command{
	Use:   "index <path>",
	Short: "Index files or directory",
	Long:  `Index a file or directory into the vector database.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]
		absPath, _ := filepath.Abs(path)

		fmt.Printf("📚 Indexing...\n")
		fmt.Printf("   Path: %s\n", absPath)
		fmt.Printf("   Recursive: %v\n", indexRecursive)
		fmt.Printf("   Patterns: %v\n", indexPatterns)
		fmt.Printf("   Collection: %s\n", indexCollection)

		// Get service from manager
		svc := manager.GetService()
		if svc == nil {
			fmt.Println("   [error] Service not initialized")
			return fmt.Errorf("service not initialized")
		}

		// Execute indexing
		ctx := context.Background()

		// Check if path is a directory
		info, err := os.Stat(absPath)
		if err != nil {
			return fmt.Errorf("failed to stat path: %w", err)
		}

		if info.IsDir() && indexRecursive {
			// Index directory
			if err := svc.IndexDirectory(ctx, absPath); err != nil {
				return fmt.Errorf("failed to index directory: %w", err)
			}
		} else {
			// Index single file
			source := core.Source{
				Type: "", // Auto-detect from extension
				Path: absPath,
			}
			if err := svc.Index(ctx, source); err != nil {
				return fmt.Errorf("failed to index file: %w", err)
			}
		}

		fmt.Println("✅ Indexed successfully")

		return nil
	},
}

func init() {
	indexCmd.Flags().BoolVarP(&indexRecursive, "recursive", "r", true, "Recursively index subdirectories")
	indexCmd.Flags().StringSliceVarP(&indexPatterns, "patterns", "p", []string{"*.md", "*.txt"}, "File patterns to match")
	indexCmd.Flags().StringVar(&indexCollection, "collection", "default", "Target collection name")
}
