package main

import (
	"context"
	"flag"
	"log"
	"os"

	"microncli/library/grpcclient"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	configPath := flag.String("config", "config.json", "Path to the MCP tool configuration JSON file")
	grpcAddress := flag.String("grpc-address", "", "Override the gRPC address in the configuration file")
	flag.Parse()

	config, err := LoadConfig(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	if *grpcAddress != "" {
		config.GRPCAddress = *grpcAddress
	}

	client, err := grpcclient.New(config.GRPCAddress)
	if err != nil {
		log.Fatalf("connect to Micron gRPC service at %q: %v", config.GRPCAddress, err)
	}
	defer client.Close()

	server, err := NewMCPServer(config, client)
	if err != nil {
		log.Fatal(err)
	}
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("MCP server stopped: %v", err)
		os.Exit(1)
	}
}
