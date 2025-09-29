package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"bytes"

	"github.com/figma-api/mcp-server/config"
	"github.com/figma-api/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func PostwebhookHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		// Create properly typed request body using the generated schema
		var requestBody map[string]interface{}
		
		// Optimized: Single marshal/unmarshal with JSON tags handling field mapping
		if argsJSON, err := json.Marshal(args); err == nil {
			if err := json.Unmarshal(argsJSON, &requestBody); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to convert arguments to request type: %v", err)), nil
			}
		} else {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal arguments: %v", err)), nil
		}
		
		bodyBytes, err := json.Marshal(requestBody)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to encode request body", err), nil
		}
		url := fmt.Sprintf("%s/v2/webhooks", cfg.BaseURL)
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// Set authentication based on auth type
		// Fallback to single auth parameter
		if cfg.APIKey != "" {
			req.Header.Set("X-Figma-Token", cfg.APIKey)
		}
		
		// Add custom headers if provided
		
		// Set client identification headers
		req.Header.Set("X-Request-Source", "Codeglide-MCP-generator")
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result models.WebhookV2
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreatePostwebhookTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_v2_webhooks",
		mcp.WithDescription("Create a webhook"),
		mcp.WithString("context_id", mcp.Required(), mcp.Description("Input parameter: The id of the context you want to receive updates about.")),
		mcp.WithString("description", mcp.Description("Input parameter: User provided description or name for the webhook. Max length 150 characters.")),
		mcp.WithString("endpoint", mcp.Required(), mcp.Description("Input parameter: The HTTP endpoint that will receive a POST request when the event triggers. Max length 2048 characters.")),
		mcp.WithString("event_type", mcp.Required(), mcp.Description("Input parameter: An enum representing the possible events that a webhook can subscribe to")),
		mcp.WithString("passcode", mcp.Required(), mcp.Description("Input parameter: String that will be passed back to your webhook endpoint to verify that it is being called by Figma. Max length 100 characters.")),
		mcp.WithString("status", mcp.Description("Input parameter: An enum representing the possible statuses you can set a webhook to:\n- `ACTIVE`: The webhook is healthy and receive all events\n- `PAUSED`: The webhook is paused and will not receive any events")),
		mcp.WithString("team_id", mcp.Description("Input parameter: Team id to receive updates about. This is deprecated, use 'context' and 'context_id' instead.")),
		mcp.WithString("context", mcp.Required(), mcp.Description("Input parameter: Context to create the webhook for. Must be \"team\", \"project\", or \"file\".")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    PostwebhookHandler(cfg),
	}
}
