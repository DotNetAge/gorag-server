package main

import (
	"context"
	"fmt"

	"github.com/DotNetAge/gorag/rag"
	"github.com/spf13/cobra"
)

var (
	queryTopK       int
	queryCollection string
	queryWithSources bool
)

var queryCmd = &cobra.Command{
	Use:   "query <question>",
	Short: "Query the knowledge base",
	Long:  `Query the indexed knowledge base with a question.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		question := args[0]
		
		fmt.Printf("🔍 Querying...\n")
		fmt.Printf("   Question: %s\n", question)
		fmt.Printf("   Top K: %d\n", queryTopK)
		fmt.Printf("   Collection: %s\n", queryCollection)
		fmt.Printf("   With Sources: %v\n", queryWithSources)
		
		// 实际查询逻辑
		svc := manager.GetService()
		if svc == nil {
			fmt.Println("   [error] Service not initialized. Please start the server first.")
			return nil
		}

		// 执行查询
		ctx := context.Background()
		resp, err := svc.Query(ctx, question, rag.QueryOptions{
			TopK: queryTopK,
		})
		if err != nil {
			return fmt.Errorf("failed to query: %w", err)
		}

		// 打印结果
		fmt.Println("\n✅ Answer:")
		fmt.Println(resp.Answer)

		// 打印来源
		if queryWithSources && len(resp.Sources) > 0 {
			fmt.Println("\n📚 Sources:")
			for i, source := range resp.Sources {
				fmt.Printf("   %d. %s (Score: %.2f)\n", i+1, source.Chunk.ID, source.Score)
			}
		}
		
		return nil
	},
}

func init() {
	queryCmd.Flags().IntVarP(&queryTopK, "top-k", "k", 5, "Number of top results to retrieve")
	queryCmd.Flags().StringVar(&queryCollection, "collection", "default", "Collection to query")
	queryCmd.Flags().BoolVarP(&queryWithSources, "sources", "s", false, "Include source documents in output")
}
