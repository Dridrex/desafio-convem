// Local: cmd/api/cashOutWebhook/main.go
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
	queueURL := os.Getenv("SQS_CASHOUT_QUEUE_URL") // <-- Nova variável de ambiente
	if queueURL == "" {
		log.Println("ERRO: Variável de ambiente SQS_CASHOUT_QUEUE_URL não está definida.")
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError}, nil
	}

	log.Printf("Webhook de Cash Out recebido. Enviando para a fila: %s", queueURL)

	_, err := sqsClient.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(queueURL),
		MessageBody: aws.String(request.Body),
	})

	if err != nil {
		log.Printf("ERRO ao enviar mensagem para SQS: %v", err)
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError}, nil
	}

	log.Println("Mensagem de Cash Out enviada para SQS com sucesso.")
	return events.APIGatewayProxyResponse{StatusCode: http.StatusOK, Body: `{"status":"received"}`}, nil
}

func main() {
	lambda.Start(handler)
}
