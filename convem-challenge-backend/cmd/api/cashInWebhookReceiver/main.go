// Local: cmd/api/cashinWebhook/main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

var sqsClient *sqs.Client

func init() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("Falha ao carregar configuração da AWS: %v", err)
	}
	sqsClient = sqs.NewFromConfig(cfg)
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// 1. Obter a URL da Fila SQS a partir das variáveis de ambiente
	queueURL := os.Getenv("SQS_QUEUE_URL")
	if queueURL == "" {
		log.Println("ERRO: Variável de ambiente SQS_QUEUE_URL não está definida.")
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError}, nil
	}

	// A Asaas espera uma resposta rápida, então não fazemos validações aqui.
	// Apenas recebemos o corpo da requisição e o enviamos para a fila.
	log.Printf("Webhook recebido. Enviando para a fila SQS: %s", queueURL)

	// 2. Enviar a mensagem para a Fila SQS
	_, err := sqsClient.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(queueURL),
		MessageBody: aws.String(request.Body),
	})

	if err != nil {
		log.Printf("ERRO ao enviar mensagem para SQS: %v", err)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError}, nil
	}

	// 3. Retornar 200 OK imediatamente para a Asaas
	log.Println("Mensagem enviada para SQS com sucesso.")
	return events.APIGatewayProxyResponse{StatusCode: http.StatusOK, Body: `{"status":"received"}`}, nil
}

func main() {
	lambda.Start(handler)
}
