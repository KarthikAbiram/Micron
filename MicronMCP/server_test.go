package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"microncli/library/grpcclient"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type recordingSender struct {
	command string
	payload string
	timeout time.Duration
}

func TestExampleConfigLoads(t *testing.T) {
	config, err := LoadConfig("config.example.json")
	if err != nil {
		t.Fatal(err)
	}
	if config.TimeoutSeconds != 30 || len(config.Tools) != 3 {
		t.Fatalf("unexpected example configuration: %#v", config)
	}
	wantCommands := []string{
		"Add",
		"Multiply",
		"SuperFunction",
	}
	for i, want := range wantCommands {
		if config.Tools[i].Command != want {
			t.Errorf("tools[%d].command = %q, want %q", i, config.Tools[i].Command, want)
		}
	}
}

func (sender *recordingSender) SendMessage(command, payload string, timeout time.Duration) (*grpcclient.MessageReply, error) {
	sender.command = command
	sender.payload = payload
	sender.timeout = timeout
	return &grpcclient.MessageReply{
		Payload: "ok",
		Status: &grpcclient.MessageReply_Status{
			Code:    0,
			IsError: false,
			Desc:    "Success",
		},
	}, nil
}

func TestConfiguredToolSendsCommandAndJSONPayload(t *testing.T) {
	config := Config{
		TimeoutSeconds: 12,
		Tools: []ToolConfig{{
			Name:        "echo",
			Command:     "Echo",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"},"counter":{"type":"integer"}},"required":["text","counter"]}`),
		}},
	}
	sender := &recordingSender{}
	server, err := NewMCPServer(config, sender)
	if err != nil {
		t.Fatal(err)
	}

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- server.Run(ctx, serverTransport)
	}()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "echo",
		Arguments: map[string]any{"text": "hello", "counter": json.Number("9007199254740993")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatalf("tool returned error: %#v", result.Content)
	}
	if sender.command != "Echo" {
		t.Fatalf("command = %q, want Echo", sender.command)
	}
	if sender.payload != `{"counter":9007199254740993,"text":"hello"}` {
		t.Fatalf("payload = %q, want JSON object", sender.payload)
	}
	if sender.timeout != 12*time.Second {
		t.Fatalf("timeout = %s, want 12s", sender.timeout)
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("object input returned non-text output: %#v", result.Content)
	}
	if !json.Valid([]byte(text.Text)) {
		t.Fatalf("object input returned non-JSON output: %#v", result.Content)
	}

	cancel()
	<-serverDone
}

func TestConfiguredStringToolSendsAndReturnsPlainText(t *testing.T) {
	config := Config{
		TimeoutSeconds: 12,
		Tools: []ToolConfig{{
			Name:        "echo",
			Command:     "Echo",
			InputType:   "string",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"}},"required":["text"]}`),
		}},
	}
	sender := &recordingSender{}
	server, err := NewMCPServer(config, sender)
	if err != nil {
		t.Fatal(err)
	}

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- server.Run(ctx, serverTransport)
	}()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "echo",
		Arguments: map[string]any{"text": "hello world"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatalf("tool returned error: %#v", result.Content)
	}
	if sender.payload != "hello world" {
		t.Fatalf("payload = %q, want direct string input", sender.payload)
	}
	if len(result.Content) != 1 {
		t.Fatalf("content count = %d, want 1", len(result.Content))
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok || text.Text != "ok" {
		t.Fatalf("output = %#v, want direct string %q", result.Content, "ok")
	}

	cancel()
	<-serverDone
}
