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

func PostcommentreactionHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		url := fmt.Sprintf("%s/v1/files/%s/comments/%s/reactions", cfg.BaseURL, file_key, comment_id)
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

func CreatePostcommentreactionTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_v1_files_file_key_comments_comment_id_reactions",
		mcp.WithDescription("Add a reaction to a comment"),
		mcp.WithString("file_key", mcp.Required(), mcp.Description("File to post comment reactions to. This can be a file key or branch key. Use `GET /v1/files/:key` with the `branch_data` query param to get the branch key.")),
		mcp.WithString("comment_id", mcp.Required(), mcp.Description("ID of comment to react to.")),
		mcp.WithString("emoji", mcp.Required(), mcp.Description("Input parameter: The emoji type of reaction as shortcode (e.g. `:heart:`, `:+1::skin-tone-2:`). The list of accepted emoji shortcodes can be found in [this file](https://raw.githubusercontent.com/missive/emoji-mart/main/packages/emoji-mart-data/sets/14/native.json) under the top-level emojis and aliases fields, with optional skin tone modifiers when applicable.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    PostcommentreactionHandler(cfg),
	}
}
