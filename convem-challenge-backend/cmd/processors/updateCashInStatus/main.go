package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/google/uuid"
)

type Transaction struct {
	TransactionID string  `json:"transactionId" dynamodbav:"transactionId"`
	AsaasID       string  `json:"asaasId" dynamodbav:"asaasId"`
	Status        string  `json:"status" dynamodbav:"status"`
	Type          string  `json:"type" dynamodbav:"type"`
	Amount        float64 `json:"amount" dynamodbav:"amount"`
	QRCodeData    string  `json:"qrCodeData" dynamodbav:"qrCodeData"`
	CreatedAt     string  `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt     string  `json:"updatedAt" dynamodbav:"updatedAt"`
}

type CreatePixRequest struct {
	Amount float64 `json:"amount"`
}

var dynamoClient *dynamodb.Client

func init() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("Não foi possível carregar a configuração do SDK: %v", err)
	}
	dynamoClient = dynamodb.NewFromConfig(cfg)
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var req CreatePixRequest
	err := json.Unmarshal([]byte(request.Body), &req)
	if err != nil {
		log.Printf("Erro ao decodificar o corpo da requisição: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       "Corpo da requisição inválido",
		}, nil
	}

	if req.Amount <= 0 {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       "O valor (amount) deve ser maior que zero",
		}, nil
	}

	log.Println("Simulando chamada para a API da Asaas...")
	simulatedAsaasID := "pix_charge_" + uuid.New().String()
	simulatedQRCodeData := "00020126580014br.gov.bcb.pix0136...simulated...5303986540" + fmt.Sprintf("%.2f", req.Amount) + "..."

	now := time.Now().Format(time.RFC3339)
	transaction := Transaction{
		TransactionID: uuid.New().String(),
		AsaasID:       simulatedAsaasID,
		Status:        "PENDING",
		Type:          "CASH_IN",
		Amount:        req.Amount,
		QRCodeData:    simulatedQRCodeData,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	item, err := attributevalue.MarshalMap(transaction)
	if err != nil {
		log.Printf("Erro ao fazer marshal do item do DynamoDB: %v", err)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError}, err
	}

	input := &dynamodb.PutItemInput{
		TableName: aws.String("Transactions"),
		Item:      item,
	}

	_, err = dynamoClient.PutItem(context.TODO(), input)
	if err != nil {
		log.Printf("Erro ao salvar no DynamoDB: %v", err)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError}, err
	}

	log.Printf("Transação %s salva com sucesso no DynamoDB.", transaction.TransactionID)

	responseBody, err := json.Marshal(transaction)
	if err != nil {
		log.Printf("Erro ao fazer marshal da resposta: %v", err)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError}, err
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusCreated,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(responseBody),
	}, nil
}

func main() {
	lambda.Start(handler)
}
