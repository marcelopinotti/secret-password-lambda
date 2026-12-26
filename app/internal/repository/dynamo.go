package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/marcelopinotti/secret-password-lambda/app/internal/service"
)

var _ service.Repository = (*Dynamo)(nil)

type Dynamo struct {
	client    *dynamodb.Client
	tableName string
}

func NewDynamo(client *dynamodb.Client, tableName string) *Dynamo {
	return &Dynamo{
		client:    client,
		tableName: tableName,
	}
}

// Struct auxiliar para mapear o expiresAt como Number (Unix seconds) no DynamoDB
type dynamoItem struct {
	ID        string `dynamodbav:"id"`
	Value     string `dynamodbav:"value"`
	ExpiresAt int64  `dynamodbav:"expiresAt"`
}

func (d *Dynamo) Save(ctx context.Context, secret service.Secret) error {
	record := dynamoItem{
		ID:        secret.Id,
		Value:     secret.Text,
		ExpiresAt: secret.ExpiresAt.Unix(),
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("erro ao serializar segredo: %w", err)
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(d.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(id)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return fmt.Errorf("segredo com id %s já existe: %w", secret.Id, err)
		}
		return fmt.Errorf("erro ao salvar no DynamoDB: %w", err)
	}

	return nil
}

func (d *Dynamo) Take(ctx context.Context, id string) (service.Secret, error) {
	out, err := d.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(d.tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
		ConditionExpression: aws.String("attribute_exists(id)"),
		ReturnValues:        types.ReturnValueAllOld,
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return service.Secret{}, service.ErrNotFound
		}
		return service.Secret{}, fmt.Errorf("erro ao buscar/apagar no DynamoDB: %w", err)
	}

	var record dynamoItem
	if err := attributevalue.UnmarshalMap(out.Attributes, &record); err != nil {
		return service.Secret{}, fmt.Errorf("erro ao deserializar segredo: %w", err)
	}

	return service.Secret{
		Id:        record.ID,
		Text:      record.Value,
		ExpiresAt: time.Unix(record.ExpiresAt, 0),
	}, nil
}
