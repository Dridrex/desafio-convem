#!/bin/bash

CASHOUT_URL="https://75vqmkeod9.execute-api.us-east-1.amazonaws.com/pix/cash-out"
WEBHOOK_URL="https://75vqmkeod9.execute-api.us-east-1.amazonaws.com/webhook/cash-out"
NUM_REQUESTS=100

echo "FASE 1: Tentando criar $NUM_REQUESTS transações de Cash Out..."
echo "------------------------------------------------------------"

declare -a ASAAS_IDS

for i in $(seq 1 $NUM_REQUESTS)
do
  PIX_KEY="cashout-test-$i@example.com"
  
  echo -n "Criando transação de SAQUE #$i... "

  STATUS_CODE=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST \
    -H "Content-Type: application/json" \
    -d "{\"amount\": 1.01, \"pixKey\": \"$PIX_KEY\", \"pixKeyType\": \"EMAIL\"}" \
    $CASHOUT_URL)

  ASAAS_IDS+=("trn_simulado_$i")
  echo "OK (API respondeu com Status: $STATUS_CODE)"
  
  sleep 0.1
done

echo "------------------------------------------------------------"
echo "Fase 1 concluída. ${#ASAAS_IDS[@]} IDs de teste gerados para simulação."
echo "Aguardando 5 segundos antes de iniciar a confirmação..."
sleep 5

echo ""
echo "FASE 2: Simulando a confirmação de pagamento para cada saque..."
echo "------------------------------------------------------------"

count=0
for id in "${ASAAS_IDS[@]}"
do
  count=$((count+1))
  echo -n "Confirmando transação #$count (Asaas ID: $id)... "

  STATUS_CODE=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST \
    -H "Content-Type: application/json" \
    -d "{\"event\":\"TRANSFER_CONFIRMED\",\"transfer\":{\"id\":\"$id\"}}" \
    $WEBHOOK_URL)
    
  echo "Recebido Status: $STATUS_CODE"
  sleep 0.1
done

echo "------------------------------------------------------------"
echo "Teste de ciclo completo para Cash Out concluído!"