#!/bin/bash

TABLE_NAME="Transactions"

create_transaction() {
  TRANSACTION_ID="$(date +%s%N)_$1"
  ASAAS_ID="${2,,}_seed_${1}_$(date +%s%N)"

  echo "Inserindo ${2} ${3}: ${TRANSACTION_ID}"

  aws dynamodb put-item \
    --table-name $TABLE_NAME \
    --item "{
      \"transactionId\": {\"S\": \"$TRANSACTION_ID\"},
      \"asaasId\": {\"S\": \"$ASAAS_ID\"},
      \"userId\": {\"S\": \"user_seed_$1\"},
      \"type\": {\"S\": \"$2\"},
      \"status\": {\"S\": \"$3\"},
      \"amount\": {\"N\": \"$4\"},
      \"createdAt\": {\"S\": \"$(date -u +%Y-%m-%dT%H:%M:%SZ)\"},
      \"updatedAt\": {\"S\": \"$(date -u +%Y-%m-%dT%H:%M:%SZ)\"}
    }"
}

echo "A popular a base de dados com dados de teste..."
echo "---------------------------------------------"

echo "A criar 10 depósitos confirmados..."
for i in {1..10}
do
  create_transaction $i "CASH_IN" "CONFIRMED" "100.00"
done

echo "A criar 5 saques confirmados..."
for i in {1..5}
do
  create_transaction $i "CASH_OUT" "CONFIRMED" "50.00"
done

echo "A criar transações com outros status..."
create_transaction 11 "CASH_IN" "PENDING" "25.00"
create_transaction 6 "CASH_OUT" "PENDING" "10.00"
create_transaction 12 "CASH_IN" "FAILED" "5.00"


echo "---------------------------------------------"
echo "Base de dados populada! Saldo final esperado no frontend: R$ 750,00"