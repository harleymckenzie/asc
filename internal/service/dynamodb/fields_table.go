package dynamodb

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/harleymckenzie/asc/internal/shared/format"
)

// Table field getters
var tableFieldValueGetters = map[string]FieldValueGetter{
	"Table Name":          getTableName,
	"ARN":                 getTableARN,
	"Status":              getTableStatus,
	"Created":             getTableCreated,
	"Table Class":         getTableClass,
	"Deletion Protection": getTableDeletionProtection,
	"Partition Key":       getTablePartitionKey,
	"Sort Key":            getTableSortKey,
	"Billing Mode":        getTableBillingMode,
	"Read Capacity":       getTableReadCapacity,
	"Write Capacity":      getTableWriteCapacity,
	"Capacity (R/W)":      getTableCapacity,
	"Item Count":          getTableItemCount,
	"Size":                getTableSize,
	"GSI Count":           getTableGSICount,
	"Global Indexes":      getTableGlobalIndexes,
	"Local Indexes":       getTableLocalIndexes,
	"Stream":              getTableStream,
	"Stream View Type":    getTableStreamViewType,
	"Encryption":          getTableEncryption,
	"KMS Key":             getTableKMSKey,
}

// getTableFieldValue returns the value of a field for a DynamoDB table
func getTableFieldValue(fieldName string, table types.TableDescription) (string, error) {
	if getter, exists := tableFieldValueGetters[fieldName]; exists {
		return getter(table)
	}
	return "", fmt.Errorf("field %s not found in tableFieldValueGetters", fieldName)
}

// -----------------------------------------------------------------------------
// Table field getters
// -----------------------------------------------------------------------------

func getTableName(table any) (string, error) {
	return aws.ToString(table.(types.TableDescription).TableName), nil
}

func getTableARN(table any) (string, error) {
	return aws.ToString(table.(types.TableDescription).TableArn), nil
}

func getTableStatus(table any) (string, error) {
	return format.Status(string(table.(types.TableDescription).TableStatus)), nil
}

func getTableCreated(table any) (string, error) {
	return format.TimeToStringOrEmpty(table.(types.TableDescription).CreationDateTime), nil
}

// getTableClass returns the table class. Tables created before table classes existed report
// no summary and use the Standard class.
func getTableClass(table any) (string, error) {
	t := table.(types.TableDescription)
	if t.TableClassSummary == nil || t.TableClassSummary.TableClass == "" {
		return string(types.TableClassStandard), nil
	}
	return string(t.TableClassSummary.TableClass), nil
}

func getTableDeletionProtection(table any) (string, error) {
	return format.BoolToLabel(table.(types.TableDescription).DeletionProtectionEnabled, "Enabled", "Disabled"), nil
}

func getTablePartitionKey(table any) (string, error) {
	return keyAttribute(table.(types.TableDescription), types.KeyTypeHash), nil
}

func getTableSortKey(table any) (string, error) {
	return keyAttribute(table.(types.TableDescription), types.KeyTypeRange), nil
}

// keyAttribute returns the key attribute name and its scalar type, e.g. "id (S)".
func keyAttribute(t types.TableDescription, keyType types.KeyType) string {
	for _, key := range t.KeySchema {
		if key.KeyType != keyType {
			continue
		}
		name := aws.ToString(key.AttributeName)
		for _, attr := range t.AttributeDefinitions {
			if aws.ToString(attr.AttributeName) == name {
				return fmt.Sprintf("%s (%s)", name, attr.AttributeType)
			}
		}
		return name
	}
	return ""
}

// getTableBillingMode returns the billing mode. Tables that have never changed billing mode
// report no summary and are provisioned.
func getTableBillingMode(table any) (string, error) {
	if isOnDemand(table.(types.TableDescription)) {
		return "On-demand", nil
	}
	return "Provisioned", nil
}

func isOnDemand(t types.TableDescription) bool {
	return t.BillingModeSummary != nil && t.BillingModeSummary.BillingMode == types.BillingModePayPerRequest
}

func getTableReadCapacity(table any) (string, error) {
	t := table.(types.TableDescription)
	if isOnDemand(t) || t.ProvisionedThroughput == nil {
		return "", nil
	}
	return format.Int64ToStringOrEmpty(t.ProvisionedThroughput.ReadCapacityUnits), nil
}

func getTableWriteCapacity(table any) (string, error) {
	t := table.(types.TableDescription)
	if isOnDemand(t) || t.ProvisionedThroughput == nil {
		return "", nil
	}
	return format.Int64ToStringOrEmpty(t.ProvisionedThroughput.WriteCapacityUnits), nil
}

func getTableCapacity(table any) (string, error) {
	read, _ := getTableReadCapacity(table)
	write, _ := getTableWriteCapacity(table)
	if read == "" && write == "" {
		return "", nil
	}
	return fmt.Sprintf("%s / %s", read, write), nil
}

func getTableItemCount(table any) (string, error) {
	return format.Int64ToStringOrEmpty(table.(types.TableDescription).ItemCount), nil
}

func getTableSize(table any) (string, error) {
	size := table.(types.TableDescription).TableSizeBytes
	if size == nil {
		return "", nil
	}
	return formatBytes(*size), nil
}

// formatBytes formats a byte count using binary units, e.g. "1.5 GiB".
func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}

func getTableGSICount(table any) (string, error) {
	return strconv.Itoa(len(table.(types.TableDescription).GlobalSecondaryIndexes)), nil
}

func getTableGlobalIndexes(table any) (string, error) {
	var names []string
	for _, index := range table.(types.TableDescription).GlobalSecondaryIndexes {
		names = append(names, aws.ToString(index.IndexName))
	}
	return strings.Join(names, "\n"), nil
}

func getTableLocalIndexes(table any) (string, error) {
	var names []string
	for _, index := range table.(types.TableDescription).LocalSecondaryIndexes {
		names = append(names, aws.ToString(index.IndexName))
	}
	return strings.Join(names, "\n"), nil
}

func getTableStream(table any) (string, error) {
	t := table.(types.TableDescription)
	if t.StreamSpecification == nil {
		return "Disabled", nil
	}
	return format.BoolToLabel(t.StreamSpecification.StreamEnabled, "Enabled", "Disabled"), nil
}

func getTableStreamViewType(table any) (string, error) {
	t := table.(types.TableDescription)
	if t.StreamSpecification == nil {
		return "", nil
	}
	return string(t.StreamSpecification.StreamViewType), nil
}

// getTableEncryption returns the server-side encryption type. Tables with no SSE description
// are encrypted with an AWS owned key.
func getTableEncryption(table any) (string, error) {
	t := table.(types.TableDescription)
	if t.SSEDescription == nil || t.SSEDescription.SSEType == "" {
		return "AWS owned key", nil
	}
	return string(t.SSEDescription.SSEType), nil
}

func getTableKMSKey(table any) (string, error) {
	t := table.(types.TableDescription)
	if t.SSEDescription == nil {
		return "", nil
	}
	return aws.ToString(t.SSEDescription.KMSMasterKeyArn), nil
}
