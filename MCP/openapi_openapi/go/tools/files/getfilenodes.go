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

func GetfilenodesHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		queryParams := make([]string, 0)
		if val, ok := args["ids"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("ids=%v", val))
		}
		if val, ok := args["version"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("version=%v", val))
		}
		if val, ok := args["depth"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("depth=%v", val))
		}
		if val, ok := args["geometry"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("geometry=%v", val))
		}
		if val, ok := args["plugin_data"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("plugin_data=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/v1/files/%s/nodes%s", cfg.BaseURL, file_key, queryString)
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

func CreateGetfilenodesTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v1_files_file_key_nodes",
		mcp.WithDescription("Get file JSON for specific nodes"),
		mcp.WithString("file_key", mcp.Required(), mcp.Description("File to export JSON from. This can be a file key or branch key. Use `GET /v1/files/:key` with the `branch_data` query param to get the branch key.")),
		mcp.WithString("ids", mcp.Required(), mcp.Description("A comma separated list of node IDs to retrieve and convert.")),
		mcp.WithString("version", mcp.Description("A specific version ID to get. Omitting this will get the current version of the file.")),
		mcp.WithString("depth", mcp.Description("Positive integer representing how deep into the node tree to traverse. For example, setting this to 1 will return only the children directly underneath the desired nodes. Not setting this parameter returns all nodes.\n\nNote: this parameter behaves differently from the same parameter in the `GET /v1/files/:key` endpoint. In this endpoint, the depth will be counted starting from the desired node rather than the document root node.")),
		mcp.WithString("geometry", mcp.Description("Set to \"paths\" to export vector data.")),
		mcp.WithString("plugin_data", mcp.Description("A comma separated list of plugin IDs and/or the string \"shared\". Any data present in the document written by those plugins will be included in the result in the `pluginData` and `sharedPluginData` properties.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    GetfilenodesHandler(cfg),
	}
}
