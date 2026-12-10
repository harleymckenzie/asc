// The ls command lists DynamoDB tables.

package dynamodb

import (
	"fmt"

	"github.com/harleymckenzie/asc/internal/service/dynamodb"
	"github.com/harleymckenzie/asc/internal/shared/cmdutil"
	"github.com/harleymckenzie/asc/internal/shared/tablewriter"
	"github.com/harleymckenzie/asc/internal/shared/utils"
	"github.com/spf13/cobra"
)

// Variables
var (
	list         bool
	showCapacity bool
	showIndexes  bool
	showStream   bool

	sortStatus    bool
	sortItemCount bool
	sortCreated   bool

	reverseSort bool
)

// Init function
func init() {
	newLsFlags(lsCmd)
}

// Column functions
func getListFields() []tablewriter.Field {
	return []tablewriter.Field{
		{Name: "Table Name", Category: "Table Details", Visible: true, DefaultSort: true},
		{Name: "Status", Category: "Table Details", Visible: true, SortBy: sortStatus, SortDirection: tablewriter.Asc},
		{Name: "Billing Mode", Category: "Capacity", Visible: true},
		{Name: "Capacity (R/W)", Category: "Capacity", Visible: showCapacity},
		{Name: "Item Count", Category: "Storage", Visible: true, SortBy: sortItemCount, SortDirection: tablewriter.Desc},
		{Name: "Size", Category: "Storage", Visible: true},
		{Name: "GSI Count", Category: "Indexes", Visible: showIndexes},
		{Name: "Stream", Category: "Streams", Visible: showStream},
		{Name: "Created", Category: "Table Details", Visible: true, SortBy: sortCreated, SortDirection: tablewriter.Desc},
	}
}

// Command variable
var lsCmd = &cobra.Command{
	Use:     "ls",
	Short:   "List DynamoDB tables",
	Long:    "List DynamoDB tables. Item Count and Size are updated by AWS about every six hours.",
	GroupID: "actions",
	RunE: func(cobraCmd *cobra.Command, args []string) error {
		return cmdutil.DefaultErrorHandler(ListDynamoDBTables(cobraCmd, args))
	},
}

// ListDynamoDBTables is the function for listing DynamoDB tables
func ListDynamoDBTables(cmd *cobra.Command, args []string) error {
	svc, err := cmdutil.CreateService(cmd, dynamodb.NewDynamoDBService)
	if err != nil {
		return fmt.Errorf("create dynamodb service: %w", err)
	}

	tables, err := svc.GetTables(cmd.Context(), len(cmdutil.Tags) > 0)
	if err != nil {
		return fmt.Errorf("get tables: %w", err)
	}

	tablewriter.RenderList(tablewriter.RenderListOptions{
		Title:         "DynamoDB Tables",
		PlainStyle:    list,
		Fields:        getListFields(),
		Tags:          cmdutil.Tags,
		Data:          utils.SlicesToAny(tables),
		GetFieldValue: dynamodb.GetFieldValue,
		GetTagValue:   dynamodb.GetTagValue,
		ReverseSort:   reverseSort,
	})
	return nil
}

// Flag function
func newLsFlags(cobraCmd *cobra.Command) {
	// Add flags - Output
	cobraCmd.Flags().BoolVarP(&list, "list", "l", false, "Outputs DynamoDB tables in list format.")
	cobraCmd.Flags().BoolVarP(&showCapacity, "capacity", "c", false, "Show provisioned read/write capacity.")
	cobraCmd.Flags().BoolVarP(&showIndexes, "indexes", "i", false, "Show the number of global secondary indexes.")
	cobraCmd.Flags().BoolVarP(&showStream, "stream", "S", false, "Show whether DynamoDB Streams is enabled.")
	cmdutil.AddTagFlag(cobraCmd)

	// Add flags - Sorting
	cobraCmd.Flags().BoolVarP(&sortStatus, "sort-status", "s", false, "Sort by table status.")
	cobraCmd.Flags().BoolVarP(&sortItemCount, "sort-items", "n", false, "Sort by descending item count.")
	cobraCmd.Flags().BoolVarP(&sortCreated, "sort-created", "C", false, "Sort by descending creation time.")
	cobraCmd.MarkFlagsMutuallyExclusive("sort-status", "sort-items", "sort-created")

	// Add flags - Reverse Sort
	cobraCmd.Flags().BoolVarP(&reverseSort, "reverse-sort", "r", false, "Reverse the sort order.")
}
