package main

import (
	"context"
	"flag"
	"log"
	"os"
	"time"

	"microncli/library"
	"microncli/library/grpcclient"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	configPath := flag.String("config", "config.json", "Path to the MCP tool configuration JSON file")
	network := flag.String("network", "", "Micron network containing the service")
	serviceID := flag.String("service-id", "", "Micron service ID to connect to")
	timeout := flag.Duration("timeout", 30*time.Second, "Maximum time to wait for the service connection address")
	flag.Parse()

	config, err := LoadConfig(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	grpcAddress, err := waitForGRPCAddress(*network, *serviceID, *timeout, func(network, serviceID string) (string, error) {
		connection, err := library.QueryService(network, serviceID)
		return connection.ConnectionString, err
	})
	if err != nil {
		log.Fatal(err)
	}

	client, err := grpcclient.New(grpcAddress)
	if err != nil {
		log.Fatalf("connect to Micron gRPC service at %q: %v", grpcAddress, err)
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
