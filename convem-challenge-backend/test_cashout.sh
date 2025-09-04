#!/bin/bash

API_URL="https://75vqmkeod9.execute-api.us-east-1.amazonaws.com/pix/cash-out"


echo "Iniciando teste de carga: 100 requisições para a API de Cash Out..."
echo "URL Alvo: $API_URL"
echo "------------------------------------------------------------"

for i in {1..100}
do
  PIX_KEY="teste-$i@meubanco.com"
  PIX_KEY_TYPE="EMAIL"
  AMOUNT="1.01"

  echo -n "Enviando requisição #$i... "
  
  STATUS_CODE=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST \
    -H "Content-Type: application/json" \
    -d "{\"amount\": $AMOUNT, \"pixKey\": \"$PIX_KEY\", \"pixKeyType\": \"$PIX_KEY_TYPE\"}" \
    $API_URL)
  
  echo "Recebido Status: $STATUS_CODE"
  
  sleep 0.1
done

echo "------------------------------------------------------------"
echo "Teste de carga concluído!"