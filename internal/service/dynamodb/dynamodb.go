package dynamodb

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/harleymckenzie/asc/internal/shared/awsutil"
)

type DynamoDBClientAPI interface {
	ListTables(context.Context, *dynamodb.ListTablesInput, ...func(*dynamodb.Options)) (*dynamodb.ListTablesOutput, error)
	DescribeTable(context.Context, *dynamodb.DescribeTableInput, ...func(*dynamodb.Options)) (*dynamodb.DescribeTableOutput, error)
	ListTagsOfResource(context.Context, *dynamodb.ListTagsOfResourceInput, ...func(*dynamodb.Options)) (*dynamodb.ListTagsOfResourceOutput, error)
}

// TableWithTags wraps a TableDescription with its tags.
type TableWithTags struct {
	types.TableDescription
	Tags []types.Tag
}

// DynamoDBService is a struct that holds the DynamoDB client.
type DynamoDBService struct {
	Client DynamoDBClientAPI
}

func NewDynamoDBService(ctx context.Context, profile string, region string) (*DynamoDBService, error) {
	cfg, err := awsutil.LoadDefaultConfig(ctx, profile, region)
	if err != nil {
		return nil, err
	}

	client := dynamodb.NewFromConfig(cfg.Config)
	return &DynamoDBService{Client: client}, nil
}

// GetTables returns every table in the region. Tags are fetched only when withTags is true,
// as each table costs one extra API call.
func (svc *DynamoDBService) GetTables(ctx context.Context, withTags bool) ([]TableWithTags, error) {
	var names []string
	paginator := dynamodb.NewListTablesPaginator(svc.Client, &dynamodb.ListTablesInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("list tables: %w", err)
		}
		names = append(names, page.TableNames...)
	}

	tables := make([]TableWithTags, 0, len(names))
	for _, name := range names {
		table, err := svc.describeTable(ctx, name, withTags)
		if err != nil {
			return nil, err
		}
		tables = append(tables, table)
	}
	return tables, nil
}

// GetTable returns a single table with its tags.
func (svc *DynamoDBService) GetTable(ctx context.Context, name string) (TableWithTags, error) {
	return svc.describeTable(ctx, name, true)
}

func (svc *DynamoDBService) describeTable(ctx context.Context, name string, withTags bool) (TableWithTags, error) {
	output, err := svc.Client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: &name})
	if err != nil {
		return TableWithTags{}, fmt.Errorf("describe table %s: %w", name, err)
	}
	if output.Table == nil {
		return TableWithTags{}, fmt.Errorf("table %s not found", name)
	}

	table := TableWithTags{TableDescription: *output.Table}
	if withTags && output.Table.TableArn != nil {
		tags, err := svc.getTags(ctx, *output.Table.TableArn)
		if err != nil {
			return TableWithTags{}, err
		}
		table.Tags = tags
	}
	return table, nil
}

func (svc *DynamoDBService) getTags(ctx context.Context, arn string) ([]types.Tag, error) {
	var tags []types.Tag
	var nextToken *string
	for {
		output, err := svc.Client.ListTagsOfResource(ctx, &dynamodb.ListTagsOfResourceInput{
			ResourceArn: &arn,
			NextToken:   nextToken,
		})
		if err != nil {
			return nil, fmt.Errorf("list tags for %s: %w", arn, err)
		}
		tags = append(tags, output.Tags...)
		if output.NextToken == nil {
			return tags, nil
		}
		nextToken = output.NextToken
	}
}
