package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	servePort     int
	serveGRPCPort int
	configFile    string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start GoRAG server",
	Long:  `Start the GoRAG HTTP/gRPC server with the specified configuration.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("🚀 Starting GoRAG Server...\n")
		fmt.Printf("   HTTP Port: %d\n", servePort)
		fmt.Printf("   gRPC Port: %d\n", serveGRPCPort)
		fmt.Printf("   Config: %s\n", configFile)
		
		// TODO: 实际启动逻辑
		fmt.Println("✅ Server started (placeholder)")
		
		// 等待中断信号
		select {}
	},
}

func init() {
	serveCmd.Flags().IntVarP(&servePort, "port", "p", 8080, "HTTP server port")
	serveCmd.Flags().IntVar(&serveGRPCPort, "grpc-port", 50051, "gRPC server port")
	serveCmd.Flags().StringVarP(&configFile, "config", "c", "configs/default.yaml", "Configuration file path")
}
