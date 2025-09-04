#!/bin/bash

CASHIN_URL="https://75vqmkeod9.execute-api.us-east-1.amazonaws.com/pix/cash-in"
WEBHOOK_URL="https://75vqmkeod9.execute-api.us-east-1.amazonaws.com/webhook/cash-in"
NUM_REQUESTS=100

echo "FASE 1: Criando $NUM_REQUESTS transações de Cash In..."
echo "------------------------------------------------------------"

declare -a ASAAS_IDS

for i in $(seq 1 $NUM_REQUESTS)
do
  USER_ID="full_cycle_user_$i"
  echo -n "Criando transação #$i... "

  RESPONSE=$(curl -s -X POST \
    -H "Content-Type: application/json" \
    -d "{\"amount\": 0.1$i, \"userId\": \"$USER_ID\"}" \
    $CASHIN_URL)

  ID=$(echo "$RESPONSE" | grep -o '"asaasId":"[^"]*"' | sed 's/"asaasId":"//;s/"//')

  if [[ ! -z "$ID" ]]; then
    ASAAS_IDS+=($ID)
    echo "OK (Asaas ID: $ID)"
  else
    echo "FALHA ao criar ou extrair ID. Resposta: $RESPONSE"
  fi
  sleep 0.1
done

echo "------------------------------------------------------------"
echo "${#ASAAS_IDS[@]} transações criadas com sucesso."
echo "Aguardando 5 segundos antes de iniciar a confirmação..."
sleep 5

echo ""
echo "FASE 2: Simulando a confirmação de pagamento para cada transação..."
echo "------------------------------------------------------------"

count=0
for id in "${ASAAS_IDS[@]}"
do
  count=$((count+1))
  echo -n "Confirmando transação #$count (Asaas ID: $id)... "

  STATUS_CODE=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST \
    -H "Content-Type: application/json" \
    -d "{\"event\":\"PAYMENT_RECEIVED\",\"payment\":{\"id\":\"$id\"}}" \
    $WEBHOOK_URL)
    
  echo "Recebido Status: $STATUS_CODE"
  sleep 0.1
done

echo "------------------------------------------------------------"
echo "Teste de ciclo completo concluído!"