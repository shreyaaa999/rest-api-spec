package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/figma-api/mcp-server/config"
	"github.com/figma-api/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func GetactivitylogsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["events"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("events=%v", val))
		}
		if val, ok := args["start_time"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("start_time=%v", val))
		}
		if val, ok := args["end_time"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("end_time=%v", val))
		}
		if val, ok := args["limit"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("limit=%v", val))
		}
		if val, ok := args["order"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("order=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/v1/activity_logs%s", cfg.BaseURL, queryString)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// Set authentication based on auth type
		if cfg.BearerToken != "" {
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cfg.BearerToken))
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

func CreateGetactivitylogsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v1_activity_logs",
		mcp.WithDescription("Get activity logs"),
		mcp.WithString("events", mcp.Description("Event type(s) to include in the response. Can have multiple values separated by comma. All events are returned by default.")),
		mcp.WithString("start_time", mcp.Description("Unix timestamp of the least recent event to include. This param defaults to one year ago if unspecified.")),
		mcp.WithString("end_time", mcp.Description("Unix timestamp of the most recent event to include. This param defaults to the current timestamp if unspecified.")),
		mcp.WithString("limit", mcp.Description("Maximum number of events to return. This param defaults to 1000 if unspecified.")),
		mcp.WithString("order", mcp.Description("Event order by timestamp. This param can be either \"asc\" (default) or \"desc\".")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    GetactivitylogsHandler(cfg),
	}
}
