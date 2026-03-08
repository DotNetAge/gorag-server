package main

import (
	"fmt"
	"path/filepath"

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
		
		// TODO: 实际索引逻辑
		fmt.Println("✅ Indexed successfully (placeholder)")
		
		return nil
	},
}

func init() {
	indexCmd.Flags().BoolVarP(&indexRecursive, "recursive", "r", true, "Recursively index subdirectories")
	indexCmd.Flags().StringSliceVarP(&indexPatterns, "patterns", "p", []string{"*.md", "*.txt"}, "File patterns to match")
	indexCmd.Flags().StringVar(&indexCollection, "collection", "default", "Target collection name")
}
