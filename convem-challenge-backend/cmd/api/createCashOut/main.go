// Local: cmd/api/createCashOut/main.go
package main

import (
	"bytes"
	"context"
	"encoding/json"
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

// --- ESTRUTURAS DE DADOS ---

// APIRequest para solicitar um saque.
type APIRequest struct {
	Amount     float64 `json:"amount"`
	PixKey     string  `json:"pixKey"`
	PixKeyType string  `json:"pixKeyType"` // Ex: CPF, EMAIL, PHONE, EVP
}

// AsaasRequest para iniciar uma transferência.
type AsaasRequest struct {
	Value             float64 `json:"value"`
	PixAddressKey     string  `json:"pixAddressKey"`
	PixAddressKeyType string  `json:"pixAddressKeyType"`
}

// AsaasResponse da transferência.
type AsaasResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// Transaction é a mesma estrutura de antes, reutilizada.
type Transaction struct {
	TransactionID string  `json:"transactionId" dynamodbav:"transactionId"`
	UserID        string  `json:"userId" dynamodbav:"userId"` // Podemos associar a um utilizador interno
	AsaasID       string  `json:"asaasId" dynamodbav:"asaasId"`
	Status        string  `json:"status" dynamodbav:"status"`
	Type          string  `json:"type" dynamodbav:"type"`
	Amount        float64 `json:"amount" dynamodbav:"amount"`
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
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: `{"message":"Internal server configuration error"}`}, nil
	}

	var apiReq APIRequest
	err := json.Unmarshal([]byte(request.Body), &apiReq)
	if err != nil || apiReq.Amount <= 0 || apiReq.PixKey == "" || apiReq.PixKeyType == "" {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusBadRequest, Body: `{"message":"Invalid request body"}`}, nil
	}

	asaasReqPayload := AsaasRequest{
		Value:             apiReq.Amount,
		PixAddressKey:     apiReq.PixKey,
		PixAddressKeyType: apiReq.PixKeyType,
	}
	asaasReqBytes, _ := json.Marshal(asaasReqPayload)

	asaasURL := "https://sandbox.asaas.com/api/v3/transfers"
	req, _ := http.NewRequest("POST", asaasURL, bytes.NewBuffer(asaasReqBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("access_token", asaasAPIKey)

	res, err := httpClient.Do(req)
	if err != nil {
		log.Printf("Erro ao chamar a API da Asaas: %v", err)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusBadGateway, Body: `{"message":"Failed to communicate with payment provider"}`}, nil
	}
	defer res.Body.Close()

	now := time.Now().Format(time.RFC3339)
	transaction := Transaction{
		TransactionID: uuid.New().String(),
		UserID:        "internal_user_placeholder",
		Type:          "CASH_OUT",
		Amount:        apiReq.Amount,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if res.StatusCode != http.StatusOK {
		var errorResponse map[string]interface{}
		json.NewDecoder(res.Body).Decode(&errorResponse)
		log.Printf("Asaas API retornou um erro: %s - %v", res.Status, errorResponse)

		// --- MUDANÇA PRINCIPAL ---
		// Se a Asaas deu erro, salvamos a transação como FAILED
		transaction.Status = "FAILED"
		item, _ := attributevalue.MarshalMap(transaction)
		_, dbErr := dynamoClient.PutItem(context.TODO(), &dynamodb.PutItemInput{
			TableName: aws.String(tableName),
			Item:      item,
		})
		if dbErr != nil {
			log.Printf("Erro ao salvar transação FALHADA no DynamoDB: %v", dbErr)
		}

		return events.APIGatewayProxyResponse{StatusCode: http.StatusFailedDependency, Body: `{"message":"Payment provider returned an error"}`}, nil
	}

	var asaasRes AsaasResponse
	json.NewDecoder(res.Body).Decode(&asaasRes)

	// Se a chamada foi um sucesso, salvamos como PENDING (ou o status que a Asaas retornar)
	transaction.AsaasID = asaasRes.ID
	transaction.Status = asaasRes.Status

	item, _ := attributevalue.MarshalMap(transaction)
	_, err = dynamoClient.PutItem(context.TODO(), &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      item,
	})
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
