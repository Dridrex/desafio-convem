# syntax=docker/dockerfile:1.4
# Força o Docker a puxar a imagem base para a arquitetura linux/amd64
FROM --platform=linux/amd64 golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Garante que a compilação Go também tem como alvo a arquitetura correta
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/createPixQRCode ./cmd/api/createPixQRCode

# A imagem final da AWS já é multi-arquitetura, então não precisa do --platform
FROM public.ecr.aws/lambda/provided:al2023

COPY --from=builder /app/bin/createPixQRCode /main

CMD [ "/main" ]