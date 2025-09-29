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

func GetcommentreactionsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		comment_idVal, ok := args["comment_id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: comment_id"), nil
		}
		comment_id, ok := comment_idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: comment_id"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["cursor"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("cursor=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/v1/files/%s/comments/%s/reactions%s", cfg.BaseURL, file_key, comment_id, queryString)
		req, err := http.NewRequest("GET", url, nil)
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

func CreateGetcommentreactionsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v1_files_file_key_comments_comment_id_reactions",
		mcp.WithDescription("Get reactions for a comment"),
		mcp.WithString("file_key", mcp.Required(), mcp.Description("File to get comment containing reactions from. This can be a file key or branch key. Use `GET /v1/files/:key` with the `branch_data` query param to get the branch key.")),
		mcp.WithString("comment_id", mcp.Required(), mcp.Description("ID of comment to get reactions from.")),
		mcp.WithString("cursor", mcp.Description("Cursor for pagination, retrieved from the response of the previous call.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    GetcommentreactionsHandler(cfg),
	}
}
