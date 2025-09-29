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

func GetimagesHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		if val, ok := args["scale"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("scale=%v", val))
		}
		if val, ok := args["format"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("format=%v", val))
		}
		if val, ok := args["svg_outline_text"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("svg_outline_text=%v", val))
		}
		if val, ok := args["svg_include_id"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("svg_include_id=%v", val))
		}
		if val, ok := args["svg_include_node_id"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("svg_include_node_id=%v", val))
		}
		if val, ok := args["svg_simplify_stroke"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("svg_simplify_stroke=%v", val))
		}
		if val, ok := args["contents_only"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("contents_only=%v", val))
		}
		if val, ok := args["use_absolute_bounds"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("use_absolute_bounds=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/v1/images/%s%s", cfg.BaseURL, file_key, queryString)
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

func CreateGetimagesTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v1_images_file_key",
		mcp.WithDescription("Render images of file nodes"),
		mcp.WithString("file_key", mcp.Required(), mcp.Description("File to export images from. This can be a file key or branch key. Use `GET /v1/files/:key` with the `branch_data` query param to get the branch key.")),
		mcp.WithString("ids", mcp.Required(), mcp.Description("A comma separated list of node IDs to render.")),
		mcp.WithString("version", mcp.Description("A specific version ID to get. Omitting this will get the current version of the file.")),
		mcp.WithString("scale", mcp.Description("A number between 0.01 and 4, the image scaling factor.")),
		mcp.WithString("format", mcp.Description("A string enum for the image output format.")),
		mcp.WithBoolean("svg_outline_text", mcp.Description("Whether text elements are rendered as outlines (vector paths) or as `<text>` elements in SVGs.\n\nRendering text elements as outlines guarantees that the text looks exactly the same in the SVG as it does in the browser/inside Figma.\n\nExporting as `<text>` allows text to be selectable inside SVGs and generally makes the SVG easier to read. However, this relies on the browser's rendering engine which can vary between browsers and/or operating systems. As such, visual accuracy is not guaranteed as the result could look different than in Figma.")),
		mcp.WithBoolean("svg_include_id", mcp.Description("Whether to include id attributes for all SVG elements. Adds the layer name to the `id` attribute of an svg element.")),
		mcp.WithBoolean("svg_include_node_id", mcp.Description("Whether to include node id attributes for all SVG elements. Adds the node id to a `data-node-id` attribute of an svg element.")),
		mcp.WithBoolean("svg_simplify_stroke", mcp.Description("Whether to simplify inside/outside strokes and use stroke attribute if possible instead of `<mask>`.")),
		mcp.WithBoolean("contents_only", mcp.Description("Whether content that overlaps the node should be excluded from rendering. Passing false (i.e., rendering overlaps) may increase processing time, since more of the document must be included in rendering.")),
		mcp.WithBoolean("use_absolute_bounds", mcp.Description("Use the full dimensions of the node regardless of whether or not it is cropped or the space around it is empty. Use this to export text nodes without cropping.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    GetimagesHandler(cfg),
	}
}
