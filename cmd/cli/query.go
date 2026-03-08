package main

import (
	"fmt"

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
		
		// TODO: 实际查询逻辑
		fmt.Println("\n✅ Answer (placeholder):")
		fmt.Println("This is a placeholder answer. In production, this will return the actual RAG response.")
		
		return nil
	},
}

func init() {
	queryCmd.Flags().IntVarP(&queryTopK, "top-k", "k", 5, "Number of top results to retrieve")
	queryCmd.Flags().StringVar(&queryCollection, "collection", "default", "Collection to query")
	queryCmd.Flags().BoolVarP(&queryWithSources, "sources", "s", false, "Include source documents in output")
}
