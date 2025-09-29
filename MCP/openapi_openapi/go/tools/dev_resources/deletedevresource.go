package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/figma-api/mcp-server/config"
	"github.com/figma-api/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func DeletedevresourceHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		file_keyVal, ok := args["file_key"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: file_key"), nil
		}
		file_key, ok := file_keyVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: file_key"), nil
		}
		dev_resource_idVal, ok := args["dev_resource_id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: dev_resource_id"), nil
		}
		dev_resource_id, ok := dev_resource_idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: dev_resource_id"), nil
		}
		url := fmt.Sprintf("%s/v1/files/%s/dev_resources/%s", cfg.BaseURL, file_key, dev_resource_id)
		req, err := http.NewRequest("DELETE", url, nil)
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
		var result map[string]interface{}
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

func CreateDeletedevresourceTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("delete_v1_files_file_key_dev_resources_resource_id",
		mcp.WithDescription("Delete dev resource"),
		mcp.WithString("file_key", mcp.Required(), mcp.Description("The file to delete the dev resource from. This must be a main file key, not a branch key.")),
		mcp.WithString("dev_resource_id", mcp.Required(), mcp.Description("The id of the dev resource to delete.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    DeletedevresourceHandler(cfg),
	}
}
