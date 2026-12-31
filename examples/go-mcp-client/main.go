// Zero-dependency Streamable HTTP MCP client example for ANGELLR21 Radar.
//
// Usage:
//
//	export RADAR_API_KEY="a21_live_..."
//	go run ./examples/go-mcp-client
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const defaultEndpoint = "https://radar.angellr21.com/mcp"

type rpcRequest struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      int            `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params,omitempty"`
}

func callMCP(ctx context.Context, client *http.Client, endpoint, token string, reqBody rpcRequest) (string, error) {
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return string(body), nil
}

func main() {
	token := os.Getenv("RADAR_API_KEY")
	if token == "" {
		log.Fatal("set RADAR_API_KEY=a21_live_... before running this example")
	}
	endpoint := os.Getenv("RADAR_MCP_URL")
	if endpoint == "" {
		endpoint = defaultEndpoint
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 20 * time.Second}

	initResp, err := callMCP(ctx, client, endpoint, token, rpcRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": "2025-03-26",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "radar-go-example", "version": "1.0.0"},
		},
	})
	if err != nil {
		log.Fatalf("initialize failed: %v", err)
	}
	fmt.Println("initialize:", initResp)

	creditsResp, err := callMCP(ctx, client, endpoint, token, rpcRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/call",
		Params: map[string]any{
			"name":      "check_credits",
			"arguments": map[string]any{},
		},
	})
	if err != nil {
		log.Fatalf("check_credits failed: %v", err)
	}
	fmt.Println("check_credits:", creditsResp)
}
