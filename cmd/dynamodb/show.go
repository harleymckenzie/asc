// The show command displays detailed information about a DynamoDB table.

package dynamodb

import (
	"fmt"

	"github.com/harleymckenzie/asc/internal/service/dynamodb"
	"github.com/harleymckenzie/asc/internal/shared/cmdutil"
	"github.com/harleymckenzie/asc/internal/shared/tablewriter"
	"github.com/spf13/cobra"
)

// Init function
func init() {
	newShowFlags(showCmd)
}

// getShowFields returns the DynamoDB table detail fields.
func getShowFields() []tablewriter.Field {
	return []tablewriter.Field{
		{Name: "Table Name", Category: "Table Details", Visible: true},
		{Name: "ARN", Category: "Table Details", Visible: true},
		{Name: "Status", Category: "Table Details", Visible: true},
		{Name: "Created", Category: "Table Details", Visible: true},
		{Name: "Table Class", Category: "Table Details", Visible: true},
		{Name: "Deletion Protection", Category: "Table Details", Visible: true},

		{Name: "Partition Key", Category: "Keys", Visible: true},
		{Name: "Sort Key", Category: "Keys", Visible: true},

		{Name: "Billing Mode", Category: "Capacity", Visible: true},
		{Name: "Read Capacity", Category: "Capacity", Visible: true},
		{Name: "Write Capacity", Category: "Capacity", Visible: true},

		{Name: "Item Count", Category: "Storage", Visible: true},
		{Name: "Size", Category: "Storage", Visible: true},

		{Name: "Global Indexes", Category: "Indexes", Visible: true},
		{Name: "Local Indexes", Category: "Indexes", Visible: true},

		{Name: "Stream", Category: "Streams & Encryption", Visible: true},
		{Name: "Stream View Type", Category: "Streams & Encryption", Visible: true},
		{Name: "Encryption", Category: "Streams & Encryption", Visible: true},
		{Name: "KMS Key", Category: "Streams & Encryption", Visible: true},
	}
}

// showCmd is the command for showing detailed information about a DynamoDB table.
var showCmd = &cobra.Command{
	Use:     "show <table-name>",
	Short:   "Show detailed information about a DynamoDB table",
	Aliases: []string{"describe"},
	GroupID: "actions",
	Args:    cobra.ExactArgs(1),
	RunE: func(cobraCmd *cobra.Command, args []string) error {
		return cmdutil.DefaultErrorHandler(ShowDynamoDBTable(cobraCmd, args[0]))
	},
}

// newShowFlags is the function for adding flags to the show command.
func newShowFlags(cobraCmd *cobra.Command) {
	cmdutil.AddShowFlags(cobraCmd, "vertical")
}

// ShowDynamoDBTable displays detailed information for a DynamoDB table.
func ShowDynamoDBTable(cmd *cobra.Command, name string) error {
	svc, err := cmdutil.CreateService(cmd, dynamodb.NewDynamoDBService)
	if err != nil {
		return fmt.Errorf("create dynamodb service: %w", err)
	}

	table, err := svc.GetTable(cmd.Context(), name)
	if err != nil {
		return fmt.Errorf("get table: %w", err)
	}

	detail := tablewriter.NewDetailTable(tablewriter.AscTableRenderOptions{
		Title:   fmt.Sprintf("DynamoDB Table Details\n(%s)", name),
		Columns: 3,
	})

	fields, err := tablewriter.PopulateFieldValues(table, getShowFields(), dynamodb.GetFieldValue)
	if err != nil {
		return fmt.Errorf("populate field values: %w", err)
	}

	layout := tablewriter.Horizontal
	if cmdutil.GetLayout(cmd) == "grid" {
		layout = tablewriter.Grid
	}

	detail.AddSections(tablewriter.BuildSections(fields, layout))
	tags := tablewriter.TagFields(table.Tags)
	detail.AddSection(tablewriter.BuildSection("Tags", tags, tablewriter.Horizontal))

	detail.Render()
	return nil
}
