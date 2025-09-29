package main

import (
	"github.com/figma-api/mcp-server/config"
	"github.com/figma-api/mcp-server/models"
	tools_components "github.com/figma-api/mcp-server/tools/components"
	tools_component_sets "github.com/figma-api/mcp-server/tools/component_sets"
	tools_variables "github.com/figma-api/mcp-server/tools/variables"
	tools_comments "github.com/figma-api/mcp-server/tools/comments"
	tools_styles "github.com/figma-api/mcp-server/tools/styles"
	tools_library_analytics "github.com/figma-api/mcp-server/tools/library_analytics"
	tools_dev_resources "github.com/figma-api/mcp-server/tools/dev_resources"
	tools_files "github.com/figma-api/mcp-server/tools/files"
	tools_payments "github.com/figma-api/mcp-server/tools/payments"
	tools_activity_logs "github.com/figma-api/mcp-server/tools/activity_logs"
	tools_projects "github.com/figma-api/mcp-server/tools/projects"
	tools_webhooks "github.com/figma-api/mcp-server/tools/webhooks"
	tools_comment_reactions "github.com/figma-api/mcp-server/tools/comment_reactions"
	tools_users "github.com/figma-api/mcp-server/tools/users"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_components.CreateGetteamcomponentsTool(cfg),
		tools_component_sets.CreateGetcomponentsetTool(cfg),
		tools_variables.CreateGetpublishedvariablesTool(cfg),
		tools_comments.CreateGetcommentsTool(cfg),
		tools_comments.CreatePostcommentTool(cfg),
		tools_styles.CreateGetteamstylesTool(cfg),
		tools_library_analytics.CreateGetlibraryanalyticscomponentactionsTool(cfg),
		tools_variables.CreatePostvariablesTool(cfg),
		tools_dev_resources.CreateDeletedevresourceTool(cfg),
		tools_files.CreateGetfilenodesTool(cfg),
		tools_variables.CreateGetlocalvariablesTool(cfg),
		tools_library_analytics.CreateGetlibraryanalyticsstyleusagesTool(cfg),
		tools_components.CreateGetfilecomponentsTool(cfg),
		tools_payments.CreateGetpaymentsTool(cfg),
		tools_library_analytics.CreateGetlibraryanalyticscomponentusagesTool(cfg),
		tools_styles.CreateGetfilestylesTool(cfg),
		tools_files.CreateGetimagefillsTool(cfg),
		tools_library_analytics.CreateGetlibraryanalyticsvariableactionsTool(cfg),
		tools_files.CreateGetfileTool(cfg),
		tools_files.CreateGetimagesTool(cfg),
		tools_components.CreateGetcomponentTool(cfg),
		tools_dev_resources.CreatePutdevresourcesTool(cfg),
		tools_dev_resources.CreatePostdevresourcesTool(cfg),
		tools_files.CreateGetfileversionsTool(cfg),
		tools_files.CreateGetfilemetaTool(cfg),
		tools_comments.CreateDeletecommentTool(cfg),
		tools_activity_logs.CreateGetactivitylogsTool(cfg),
		tools_projects.CreateGetteamprojectsTool(cfg),
		tools_dev_resources.CreateGetdevresourcesTool(cfg),
		tools_webhooks.CreateGetwebhooksTool(cfg),
		tools_webhooks.CreatePostwebhookTool(cfg),
		tools_comment_reactions.CreateDeletecommentreactionTool(cfg),
		tools_comment_reactions.CreateGetcommentreactionsTool(cfg),
		tools_comment_reactions.CreatePostcommentreactionTool(cfg),
		tools_styles.CreateGetstyleTool(cfg),
		tools_component_sets.CreateGetteamcomponentsetsTool(cfg),
		tools_webhooks.CreateGetwebhookrequestsTool(cfg),
		tools_library_analytics.CreateGetlibraryanalyticsstyleactionsTool(cfg),
		tools_webhooks.CreateGetteamwebhooksTool(cfg),
		tools_library_analytics.CreateGetlibraryanalyticsvariableusagesTool(cfg),
		tools_component_sets.CreateGetfilecomponentsetsTool(cfg),
		tools_users.CreateGetmeTool(cfg),
		tools_projects.CreateGetprojectfilesTool(cfg),
		tools_webhooks.CreateDeletewebhookTool(cfg),
		tools_webhooks.CreateGetwebhookTool(cfg),
		tools_webhooks.CreatePutwebhookTool(cfg),
	}
}
