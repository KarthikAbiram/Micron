package main

import (
	"context"
	"fmt"
	"time"

	"microncli/library/grpcclient"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/protobuf/encoding/protojson"
)

type messageSender interface {
	SendMessage(command, payload string, timeout time.Duration) (*grpcclient.MessageReply, error)
}

func NewMCPServer(config Config, sender messageSender) (*mcp.Server, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	if sender == nil {
		return nil, fmt.Errorf("gRPC message client must be provided")
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "micron-mcp",
		Version: "1.0.0",
	}, nil)
	timeout := time.Duration(config.TimeoutSeconds) * time.Second

	for _, configuredTool := range config.Tools {
		tool := configuredTool
		mcp.AddTool[map[string]any, any](server, &mcp.Tool{
			Name:        tool.Name,
			Description: tool.Description,
			InputSchema: tool.InputSchema,
		}, func(ctx context.Context, request *mcp.CallToolRequest, _ map[string]any) (*mcp.CallToolResult, any, error) {
			payload := request.Params.Arguments
			if len(payload) == 0 {
				payload = []byte("{}")
			}

			reply, err := sender.SendMessage(tool.Command, string(payload), timeout)
			if err != nil {
				return nil, nil, fmt.Errorf("send command %q: %w", tool.Command, err)
			}
			if reply == nil {
				return nil, nil, fmt.Errorf("command %q returned an empty gRPC reply", tool.Command)
			}

			response, err := protojson.Marshal(reply)
			if err != nil {
				return nil, nil, fmt.Errorf("encode gRPC reply: %w", err)
			}
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: string(response)}},
			}, nil, nil
		})
	}

	return server, nil
}
