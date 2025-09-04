#!/bin/bash
export GO111MODULE=on

echo "Limpando builds antigos..."
rm -rf bin
mkdir -p bin/createPixQRCode
mkdir -p bin/cashinWebhook

echo "Compilando createPixQRCode..."
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/createPixQRCode/bootstrap ./cmd/api/createPixQRCode

echo "Compilando cashinWebhook..."
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/cashinWebhook/bootstrap ./cmd/api/cashinWebhook

echo "Builds concluídos!"