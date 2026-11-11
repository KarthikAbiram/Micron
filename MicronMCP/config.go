package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type Config struct {
	GRPCAddress    string       `json:"grpcAddress"`
	TimeoutSeconds int          `json:"timeoutSeconds"`
	Tools          []ToolConfig `json:"tools"`
}

type ToolConfig struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Command     string          `json:"command"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var config Config
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return Config{}, fmt.Errorf("parse config %q: expected a single JSON value", path)
	}

	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (config *Config) Validate() error {
	if strings.TrimSpace(config.GRPCAddress) == "" {
		return fmt.Errorf("grpcAddress must be set")
	}
	if config.TimeoutSeconds < 0 {
		return fmt.Errorf("timeoutSeconds cannot be negative")
	}
	if config.TimeoutSeconds == 0 {
		config.TimeoutSeconds = 30
	}
	if len(config.Tools) == 0 {
		return fmt.Errorf("at least one tool must be configured")
	}

	names := make(map[string]struct{}, len(config.Tools))
	for i, tool := range config.Tools {
		if strings.TrimSpace(tool.Name) == "" {
			return fmt.Errorf("tools[%d].name must be set", i)
		}
		if _, exists := names[tool.Name]; exists {
			return fmt.Errorf("duplicate tool name %q", tool.Name)
		}
		names[tool.Name] = struct{}{}
		if strings.TrimSpace(tool.Command) == "" {
			return fmt.Errorf("tools[%d].command must be set", i)
		}
		if len(tool.InputSchema) == 0 {
			return fmt.Errorf("tools[%d].inputSchema must be a JSON Schema object", i)
		}

		var schema struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil || schema.Type != "object" {
			return fmt.Errorf("tools[%d].inputSchema must have type \"object\"", i)
		}
	}
	return nil
}
