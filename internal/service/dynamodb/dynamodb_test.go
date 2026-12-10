package dynamodb

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockDynamoDBClient is a mock implementation of DynamoDBClientAPI for unit tests.
type MockDynamoDBClient struct {
	mock.Mock
}

func (m *MockDynamoDBClient) ListTables(ctx context.Context, params *dynamodb.ListTablesInput, optFns ...func(*dynamodb.Options)) (*dynamodb.ListTablesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dynamodb.ListTablesOutput), args.Error(1)
}

func (m *MockDynamoDBClient) DescribeTable(ctx context.Context, params *dynamodb.DescribeTableInput, optFns ...func(*dynamodb.Options)) (*dynamodb.DescribeTableOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dynamodb.DescribeTableOutput), args.Error(1)
}

func (m *MockDynamoDBClient) ListTagsOfResource(ctx context.Context, params *dynamodb.ListTagsOfResourceInput, optFns ...func(*dynamodb.Options)) (*dynamodb.ListTagsOfResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dynamodb.ListTagsOfResourceOutput), args.Error(1)
}

func describeOutput(name string) *dynamodb.DescribeTableOutput {
	return &dynamodb.DescribeTableOutput{Table: &types.TableDescription{
		TableName:   aws.String(name),
		TableArn:    aws.String("arn:aws:dynamodb:eu-west-1:123456789012:table/" + name),
		TableStatus: types.TableStatusActive,
	}}
}

func tableNameIs(name string) any {
	return mock.MatchedBy(func(in *dynamodb.DescribeTableInput) bool { return aws.ToString(in.TableName) == name })
}

func TestGetTables_PaginatesAndSkipsTags(t *testing.T) {
	client := &MockDynamoDBClient{}
	client.On("ListTables", mock.Anything, mock.MatchedBy(func(in *dynamodb.ListTablesInput) bool { return in.ExclusiveStartTableName == nil })).
		Return(&dynamodb.ListTablesOutput{TableNames: []string{"a", "b"}, LastEvaluatedTableName: aws.String("b")}, nil)
	client.On("ListTables", mock.Anything, mock.MatchedBy(func(in *dynamodb.ListTablesInput) bool { return aws.ToString(in.ExclusiveStartTableName) == "b" })).
		Return(&dynamodb.ListTablesOutput{TableNames: []string{"c"}}, nil)
	for _, name := range []string{"a", "b", "c"} {
		client.On("DescribeTable", mock.Anything, tableNameIs(name)).Return(describeOutput(name), nil)
	}

	svc := &DynamoDBService{Client: client}
	tables, err := svc.GetTables(context.Background(), false)

	assert.NoError(t, err)
	assert.Len(t, tables, 3)
	assert.Equal(t, "c", aws.ToString(tables[2].TableName))
	client.AssertNotCalled(t, "ListTagsOfResource", mock.Anything, mock.Anything)
}

func TestGetTables_FetchesTagsAcrossPages(t *testing.T) {
	client := &MockDynamoDBClient{}
	client.On("ListTables", mock.Anything, mock.Anything).Return(&dynamodb.ListTablesOutput{TableNames: []string{"a"}}, nil)
	client.On("DescribeTable", mock.Anything, tableNameIs("a")).Return(describeOutput("a"), nil)
	client.On("ListTagsOfResource", mock.Anything, mock.MatchedBy(func(in *dynamodb.ListTagsOfResourceInput) bool { return in.NextToken == nil })).
		Return(&dynamodb.ListTagsOfResourceOutput{Tags: []types.Tag{{Key: aws.String("env"), Value: aws.String("prod")}}, NextToken: aws.String("t1")}, nil)
	client.On("ListTagsOfResource", mock.Anything, mock.MatchedBy(func(in *dynamodb.ListTagsOfResourceInput) bool { return aws.ToString(in.NextToken) == "t1" })).
		Return(&dynamodb.ListTagsOfResourceOutput{Tags: []types.Tag{{Key: aws.String("team"), Value: aws.String("core")}}}, nil)

	svc := &DynamoDBService{Client: client}
	tables, err := svc.GetTables(context.Background(), true)

	assert.NoError(t, err)
	assert.Len(t, tables, 1)
	env, _ := GetTagValue("env", tables[0])
	team, _ := GetTagValue("team", tables[0])
	assert.Equal(t, "prod", env)
	assert.Equal(t, "core", team)
}

func TestFieldValues(t *testing.T) {
	onDemand := TableWithTags{TableDescription: types.TableDescription{
		TableName:             aws.String("orders"),
		TableStatus:           types.TableStatusActive,
		BillingModeSummary:    &types.BillingModeSummary{BillingMode: types.BillingModePayPerRequest},
		ProvisionedThroughput: &types.ProvisionedThroughputDescription{ReadCapacityUnits: aws.Int64(0), WriteCapacityUnits: aws.Int64(0)},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("pk"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("sk"), KeyType: types.KeyTypeRange},
		},
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("pk"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("sk"), AttributeType: types.ScalarAttributeTypeN},
		},
		TableSizeBytes: aws.Int64(1536),
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndexDescription{
			{IndexName: aws.String("gsi1")},
			{IndexName: aws.String("gsi2")},
		},
	}}
	provisioned := TableWithTags{TableDescription: types.TableDescription{
		ProvisionedThroughput: &types.ProvisionedThroughputDescription{ReadCapacityUnits: aws.Int64(5), WriteCapacityUnits: aws.Int64(10)},
	}}

	cases := []struct {
		name     string
		table    TableWithTags
		field    string
		expected string
	}{
		{"partition key", onDemand, "Partition Key", "pk (S)"},
		{"sort key", onDemand, "Sort Key", "sk (N)"},
		{"no sort key", provisioned, "Sort Key", ""},
		{"on-demand billing", onDemand, "Billing Mode", "On-demand"},
		{"on-demand has no capacity", onDemand, "Capacity (R/W)", ""},
		{"provisioned without summary", provisioned, "Billing Mode", "Provisioned"},
		{"provisioned capacity", provisioned, "Capacity (R/W)", "5 / 10"},
		{"size", onDemand, "Size", "1.5 KiB"},
		{"no size", provisioned, "Size", ""},
		{"gsi count", onDemand, "GSI Count", "2"},
		{"default table class", provisioned, "Table Class", "STANDARD"},
		{"default encryption", provisioned, "Encryption", "AWS owned key"},
		{"stream disabled", provisioned, "Stream", "Disabled"},
		{"no item count", provisioned, "Item Count", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			value, err := GetFieldValue(tc.field, tc.table)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, value)
		})
	}

	_, err := GetFieldValue("Nope", onDemand)
	assert.Error(t, err)
}

func TestFormatBytes(t *testing.T) {
	assert.Equal(t, "0 B", formatBytes(0))
	assert.Equal(t, "1023 B", formatBytes(1023))
	assert.Equal(t, "1.0 MiB", formatBytes(1024*1024))
	assert.Equal(t, "2.5 GiB", formatBytes(5*1024*1024*1024/2))
}

func TestIsTerminalTableState(t *testing.T) {
	assert.True(t, IsTerminalTableState("ACTIVE"))
	assert.True(t, IsTerminalTableState("INACCESSIBLE_ENCRYPTION_CREDENTIALS"))
	assert.False(t, IsTerminalTableState("CREATING"))
	assert.False(t, IsTerminalTableState("UPDATING"))
}
