package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	chatCollection string
	chatHistory    int
)

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Interactive chat mode",
	Long:  `Start an interactive chat session with the knowledge base.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("💬 Entering chat mode (collection: %s)\n", chatCollection)
		fmt.Println("Type 'exit' or 'quit' to end the session.")
		fmt.Println()
		
		scanner := bufio.NewScanner(os.Stdin)
		
		for {
			fmt.Print("You: ")
			if !scanner.Scan() {
				break
			}
			
			input := strings.TrimSpace(scanner.Text())
			if input == "" {
				continue
			}
			
			if input == "exit" || input == "quit" {
				fmt.Println("👋 Goodbye!")
				break
			}
			
			fmt.Printf("\n🤖 GoRAG: [Placeholder response to: %s]\n\n", input)
		}
		
		return scanner.Err()
	},
}

func init() {
	chatCmd.Flags().StringVar(&chatCollection, "collection", "default", "Collection to use for chat")
	chatCmd.Flags().IntVarP(&chatHistory, "history", "n", 10, "Number of conversation history to maintain")
}
