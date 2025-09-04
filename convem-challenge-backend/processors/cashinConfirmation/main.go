package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type EventPayload struct {
	Payment PaymentInfo `json:"payment"`
}
type PaymentInfo struct {
	ID string `json:"id"`
}

type TransactionIDHolder struct {
	TransactionID string `dynamodbav:"transactionId"`
}

var dynamoClient *dynamodb.Client

func init() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("Falha ao carregar configuração da AWS: %v", err)
	}
	dynamoClient = dynamodb.NewFromConfig(cfg)
}

func handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	tableName := os.Getenv("DYNAMODB_TABLE_NAME")
	if tableName == "" {
		log.Println("ERRO: Variável de ambiente DYNAMODB_TABLE_NAME não está definida.")
		return fmt.Errorf("DYNAMODB_TABLE_NAME not set")
	}

	for _, message := range sqsEvent.Records {
		log.Printf("Processando mensagem SQS: %s", message.MessageId)

		var payload EventPayload
		err := json.Unmarshal([]byte(message.Body), &payload)
		if err != nil {
			log.Printf("Erro ao decodificar corpo da mensagem SQS: %v", err)
			continue
		}

		asaasPaymentID := payload.Payment.ID
		if asaasPaymentID == "" {
			log.Printf("ID de pagamento não encontrado no payload da mensagem")
			continue
		}

		keyEx := expression.Key("asaasId").Equal(expression.Value(asaasPaymentID))
		expr, _ := expression.NewBuilder().WithKeyCondition(keyEx).Build()

		queryInput := &dynamodb.QueryInput{
			TableName:                 aws.String(tableName),
			IndexName:                 aws.String("AsaasIdIndex"),
			KeyConditionExpression:    expr.KeyCondition(),
			ExpressionAttributeNames:  expr.Names(),
			ExpressionAttributeValues: expr.Values(),
		}

		result, err := dynamoClient.Query(context.TODO(), queryInput)
		if err != nil || len(result.Items) == 0 {
			log.Printf("Erro ao procurar transação ou transação não encontrada para asaasId %s: %v", asaasPaymentID, err)
			continue
		}

		var foundTx TransactionIDHolder
		attributevalue.UnmarshalMap(result.Items[0], &foundTx)
		transactionID := foundTx.TransactionID

		update := expression.Set(expression.Name("status"), expression.Value("CONFIRMED")).
			Set(expression.Name("updatedAt"), expression.Value(time.Now().Format(time.RFC3339)))
		expr, _ = expression.NewBuilder().WithUpdate(update).Build()

		updateInput := &dynamodb.UpdateItemInput{
			TableName: aws.String(tableName),
			Key: map[string]types.AttributeValue{
				"transactionId": &types.AttributeValueMemberS{Value: transactionID},
			},
			UpdateExpression:          expr.Update(),
			ExpressionAttributeNames:  expr.Names(),
			ExpressionAttributeValues: expr.Values(),
		}

		_, err = dynamoClient.UpdateItem(context.TODO(), updateInput)
		if err != nil {
			log.Printf("Erro ao atualizar o status da transação %s: %v", transactionID, err)
			return fmt.Errorf("failed to update transaction %s", transactionID)
		}
		log.Printf("Transação %s atualizada para CONFIRMED com sucesso!", transactionID)
	}
	return nil
}

func main() {
	lambda.Start(handler)
}
