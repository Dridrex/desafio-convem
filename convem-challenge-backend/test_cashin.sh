#!/bin/bash

API_URL="https://75vqmkeod9.execute-api.us-east-1.amazonaws.com/pix/cash-in"


echo "Iniciando teste de carga: 100 requisições para a API de Cash In..."
echo "URL Alvo: $API_URL"
echo "------------------------------------------------------------"

for i in {1..100}
do
  USER_ID="stress_test_user_$i"
  
  echo -n "Enviando requisição #$i... "
  
  STATUS_CODE=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST \
    -H "Content-Type: application/json" \
    -d "{\"amount\": 1.23, \"userId\": \"$USER_ID\"}" \
    $API_URL)
  
  echo "Recebido Status: $STATUS_CODE"
  
  sleep 0.1
done

echo "------------------------------------------------------------"
echo "Teste de carga concluído!"