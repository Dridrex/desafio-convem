package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type Transaction struct {
	TransactionID string  `json:"transactionId" dynamodbav:"transactionId"`
	UserID        string  `json:"userId,omitempty" dynamodbav:"userId,omitempty"`
	AsaasID       string  `json:"asaasId" dynamodbav:"asaasId"`
	Status        string  `json:"status" dynamodbav:"status"`
	Type          string  `json:"type" dynamodbav:"type"`
	Amount        float64 `json:"amount" dynamodbav:"amount"`
	QRCodePayload string  `json:"qrCodePayload,omitempty" dynamodbav:"qrCodePayload,omitempty"`
	QRCodeImage   string  `json:"qrCodeImage,omitempty" dynamodbav:"qrCodeImage,omitempty"`
	CreatedAt     string  `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt     string  `json:"updatedAt" dynamodbav:"updatedAt"`
}

var dynamoClient *dynamodb.Client

func init() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("Falha ao carregar configuração da AWS: %v", err)
	}
	dynamoClient = dynamodb.NewFromConfig(cfg)
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	tableName := os.Getenv("DYNAMODB_TABLE_NAME")
	if tableName == "" {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: `{"message":"Internal server configuration error"}`}, nil
	}

	var items []map[string]types.AttributeValue
	var err error

	statusFilter, hasStatusFilter := request.QueryStringParameters["status"]

	if hasStatusFilter && statusFilter != "" {
		log.Printf("A executar Query com filtro de status: %s", statusFilter)
		keyEx := expression.Key("status").Equal(expression.Value(statusFilter))
		expr, _ := expression.NewBuilder().WithKeyCondition(keyEx).Build()

		queryInput := &dynamodb.QueryInput{
			TableName:                 aws.String(tableName),
			IndexName:                 aws.String("StatusIndex"),
			KeyConditionExpression:    expr.KeyCondition(),
			ExpressionAttributeNames:  expr.Names(),
			ExpressionAttributeValues: expr.Values(),
		}

		result, queryErr := dynamoClient.Query(context.TODO(), queryInput)
		if result != nil {
			items = result.Items
		}
		err = queryErr
	} else {
		log.Println("A executar Scan para buscar todas as transações.")
		result, scanErr := dynamoClient.Scan(ctx, &dynamodb.ScanInput{
			TableName: aws.String(tableName),
		})
		if result != nil {
			items = result.Items
		}
		err = scanErr
	}

	if err != nil {
		log.Printf("Erro ao buscar dados do DynamoDB: %v", err)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: `{"message":"Failed to fetch transactions"}`}, nil
	}

	var transactions []Transaction
	attributevalue.UnmarshalListOfMaps(items, &transactions)

	responseBody, _ := json.Marshal(transactions)

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Headers:    map[string]string{"Content-Type": "application/json", "Access-Control-Allow-Origin": "*"},
		Body:       string(responseBody),
	}, nil
}

func main() {
	lambda.Start(handler)
}
