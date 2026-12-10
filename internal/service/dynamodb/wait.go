package dynamodb

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

var dynamodbTerminalStates = map[string]bool{
	"active":                              true,
	"archived":                            true,
	"inaccessible_encryption_credentials": true,
}

// IsTerminalTableState returns true if the DynamoDB table status is stable.
func IsTerminalTableState(status string) bool {
	return dynamodbTerminalStates[strings.ToLower(status)]
}

// GetTableStatus returns the current status of a DynamoDB table.
func (svc *DynamoDBService) GetTableStatus(ctx context.Context, tableName string) (string, error) {
	output, err := svc.Client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: &tableName,
	})
	if err != nil {
		return "", fmt.Errorf("describe table: %w", err)
	}
	if output.Table == nil || output.Table.TableStatus == "" {
		return "", fmt.Errorf("table %s has no status", tableName)
	}
	return string(output.Table.TableStatus), nil
}
