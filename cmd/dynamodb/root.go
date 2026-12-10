package dynamodb

import (
	"github.com/harleymckenzie/asc/internal/shared/cmdutil"
	"github.com/spf13/cobra"
)

// NewDynamoDBRootCmd creates and configures the root command for DynamoDB operations
func NewDynamoDBRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "dynamodb",
		Short:   "Perform DynamoDB operations",
		Long:    "Manage DynamoDB tables",
		Aliases: []string{"ddb", "dynamo"},
		GroupID: "service",
	}

	// Add action commands
	cmd.AddCommand(lsCmd)
	cmd.AddCommand(showCmd)
	cmd.AddCommand(waitCmd)

	// Add command groups for better organization
	cmd.AddGroup(cmdutil.ActionGroups()...)

	return cmd
}
