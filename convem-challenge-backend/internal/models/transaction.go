package models

import "time"

type Transaction struct {
	UserID         string    `json:"userId" dynamodbav:"userId"`
	TransactionID  string    `json:"transactionID" dynamodbav:"transactionID"`
	Type           string    `json:"type" dynamodbav:"type"`
	Amount         float64   `json:"amount" dynamodbav:"amount"`
	Status         string    `json:"status" dynamodbav:"status"`
	AsaasPaymentID string    `json:"asaasPaymentId" dynamodbav:"asaasPaymentId"`
	QRCodePayload  string    `json:"qrCodePayload" dynamodbav:"qrCodePayload"`
	CreatedAt      time.Time `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt" dynamodbav:"updatedAt"`
}
