package tablewriter

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	ddbTypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	ec2Types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	ecsTypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	efsTypes "github.com/aws/aws-sdk-go-v2/service/efs/types"
	iamTypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	orgTypes "github.com/aws/aws-sdk-go-v2/service/organizations/types"
	rdsTypes "github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/stretchr/testify/assert"
)

func TestTagFields_EverySDKTagType(t *testing.T) {
	key, value := aws.String("env"), aws.String("prod")
	expected := []Field{{Category: "Tag", Name: "env", Value: "prod"}}

	cases := map[string]any{
		"dynamodb":      []ddbTypes.Tag{{Key: key, Value: value}},
		"ec2":           []ec2Types.Tag{{Key: key, Value: value}},
		"ecs":           []ecsTypes.Tag{{Key: key, Value: value}},
		"efs":           []efsTypes.Tag{{Key: key, Value: value}},
		"iam":           []iamTypes.Tag{{Key: key, Value: value}},
		"organizations": []orgTypes.Tag{{Key: key, Value: value}},
		"rds":           []rdsTypes.Tag{{Key: key, Value: value}},
	}
	for name, tags := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, expected, TagFields(tags))
		})
	}
}

func TestTagFields_SkipsIncompleteTags(t *testing.T) {
	tags := []ec2Types.Tag{
		{Key: aws.String("a"), Value: aws.String("1")},
		{Key: aws.String("b")},
		{Value: aws.String("3")},
	}
	assert.Equal(t, []Field{{Category: "Tag", Name: "a", Value: "1"}}, TagFields(tags))
}

func TestTagFields_UnsupportedInput(t *testing.T) {
	assert.Nil(t, TagFields(nil))
	assert.Nil(t, TagFields("not a slice"))
	assert.Nil(t, TagFields([]string{"a"}))
	assert.Nil(t, TagFields([]ec2Types.Tag{}))
}
