package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/google/uuid"
)

type APIRequest struct {
	Amount float64 `json:"amount"`
	UserID string  `json:"userId"`
}

type AsaasRequest struct {
	Value       float64 `json:"value"`
	Description string  `json:"description"`
}

type AsaasResponse struct {
	ID           string `json:"id"`
	EncodedImage string `json:"encodedImage"`
	Payload      string `json:"payload"`
}

type Transaction struct {
	TransactionID string  `json:"transactionId" dynamodbav:"transactionId"`
	UserID        string  `json:"userId" dynamodbav:"userId"`
	AsaasID       string  `json:"asaasId" dynamodbav:"asaasId"`
	Status        string  `json:"status" dynamodbav:"status"`
	Type          string  `json:"type" dynamodbav:"type"`
	Amount        float64 `json:"amount" dynamodbav:"amount"`
	QRCodePayload string  `json:"qrCodePayload" dynamodbav:"qrCodePayload"`
	QRCodeImage   string  `json:"qrCodeImage" dynamodbav:"qrCodeImage"`
	CreatedAt     string  `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt     string  `json:"updatedAt" dynamodbav:"updatedAt"`
}

var (
	dynamoClient *dynamodb.Client
	httpClient   *http.Client
)

func init() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("Falha ao carregar configuração da AWS: %v", err)
	}
	dynamoClient = dynamodb.NewFromConfig(cfg)
	httpClient = &http.Client{Timeout: 10 * time.Second}
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	asaasAPIKey := os.Getenv("ASAAS_API_KEY")
	tableName := os.Getenv("DYNAMODB_TABLE_NAME")
	if asaasAPIKey == "" || tableName == "" {
		log.Println("ERRO: Variáveis de ambiente ASAAS_API_KEY ou DYNAMODB_TABLE_NAME não estão definidas.")
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: `{"message":"Internal server configuration error"}`}, nil
	}

	var apiReq APIRequest
	err := json.Unmarshal([]byte(request.Body), &apiReq)
	if err != nil || apiReq.Amount <= 0 || apiReq.UserID == "" {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusBadRequest, Body: `{"message":"Invalid request body"}`}, nil
	}

	asaasReqPayload := AsaasRequest{
		Value:       apiReq.Amount,
		Description: fmt.Sprintf("PIX usuario: %s", apiReq.UserID),
	}
	asaasReqBytes, _ := json.Marshal(asaasReqPayload)

	asaasURL := "https://sandbox.asaas.com/api/v3/pix/qrCodes/static"
	req, _ := http.NewRequest("POST", asaasURL, bytes.NewBuffer(asaasReqBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("access_token", asaasAPIKey)

	res, err := httpClient.Do(req)
	if err != nil {
		log.Printf("Erro ao chamar a API da Asaas: %v", err)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusBadGateway, Body: `{"message":"Failed to communicate with payment provider"}`}, nil
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var errorResponse map[string]interface{}
		json.NewDecoder(res.Body).Decode(&errorResponse)
		log.Printf("Asaas API retornou um erro: %s - %v", res.Status, errorResponse)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusFailedDependency, Body: `{"message":"Payment provider returned an error"}`}, nil
	}

	var asaasRes AsaasResponse
	if err := json.NewDecoder(res.Body).Decode(&asaasRes); err != nil {
		log.Printf("Erro ao decodificar a resposta da Asaas: %v", err)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: `{"message":"Failed to parse payment provider response"}`}, nil
	}

	now := time.Now().Format(time.RFC3339)
	transaction := Transaction{
		TransactionID: uuid.New().String(),
		UserID:        apiReq.UserID,
		AsaasID:       asaasRes.ID,
		Status:        "PENDING",
		Type:          "CASH_IN",
		Amount:        apiReq.Amount,
		QRCodePayload: asaasRes.Payload,
		QRCodeImage:   asaasRes.EncodedImage,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	item, _ := attributevalue.MarshalMap(transaction)
	input := &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      item,
	}

	_, err = dynamoClient.PutItem(context.TODO(), input)
	if err != nil {
		log.Printf("Erro ao salvar no DynamoDB: %v", err)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: `{"message":"Failed to save transaction"}`}, nil
	}

	responseBody, _ := json.Marshal(transaction)
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(responseBody),
	}, nil
}

func main() {
	lambda.Start(handler)
}
