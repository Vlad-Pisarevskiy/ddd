#!/usr/bin/env bash
set -e
BASE=${BASE:-http://localhost:8080}

id() { grep -o '"id":"[^"]*"' | head -n1 | cut -d'"' -f4; }

echo "== health =="
curl -s $BASE/healthz; echo -e "\n"

echo "== системный счёт-эмитент USD =="
SYS=$(curl -s -XPOST $BASE/accounts/system -d '{"currency":"USD"}' | id)
echo "system id = $SYS"

echo "== два пользовательских счёта =="
U1=$(curl -s -XPOST $BASE/accounts/user -d '{"user_id":"alice","currency":"USD"}' | id)
U2=$(curl -s -XPOST $BASE/accounts/user -d '{"user_id":"bob","currency":"USD"}'   | id)
echo "alice = $U1"
echo "bob   = $U2"
echo

echo "== пополнение alice на \$50.00 (5000) =="
curl -s -XPOST $BASE/deposit  -d "{\"to\":\"$U1\",\"amount\":5000,\"key\":\"dep-1\"}"; echo

echo "== перевод \$20.00 alice -> bob =="
TX=$(curl -s -XPOST $BASE/transfer -d "{\"from\":\"$U1\",\"to\":\"$U2\",\"amount\":2000,\"key\":\"tr-1\"}")
echo "$TX"
TXID=$(echo "$TX" | id); echo

echo "== снятие \$10.00 у bob =="
curl -s -XPOST $BASE/withdraw -d "{\"from\":\"$U2\",\"amount\":1000,\"key\":\"wd-1\"}"; echo -e "\n"

echo "== балансы (ожидаем alice=3000, bob=1000, system=-4000) =="
echo -n "alice : "; curl -s $BASE/accounts/$U1;  echo
echo -n "bob   : "; curl -s $BASE/accounts/$U2;  echo
echo -n "system: "; curl -s $BASE/accounts/$SYS; echo -e "\n"

echo "== транзакция перевода по id =="
curl -s $BASE/transactions/$TXID; echo -e "\n"

echo "== идемпотентность: повтор dep-1 с другой суммой -> баланс НЕ меняется =="
curl -s -XPOST $BASE/deposit -d "{\"to\":\"$U1\",\"amount\":9999,\"key\":\"dep-1\"}" >/dev/null
echo -n "alice всё ещё 3000: "; curl -s $BASE/accounts/$U1; echo -e "\n"

echo "== заморозка alice, затем попытка пополнения (ожидаем 422) =="
curl -s -o /dev/null -w "freeze:    %{http_code}\n" -XPOST $BASE/accounts/$U1/freeze
curl -s -w " [%{http_code}]\n" -XPOST $BASE/deposit -d "{\"to\":\"$U1\",\"amount\":100,\"key\":\"dep-x\"}"

echo "== ошибки-инварианты =="
echo -n "овердрафт (999999 у bob): "; curl -s -w " [%{http_code}]\n" -XPOST $BASE/withdraw -d "{\"from\":\"$U2\",\"amount\":999999,\"key\":\"wd-x\"}"
echo -n "неизвестная валюта:       "; curl -s -w " [%{http_code}]\n" -XPOST $BASE/accounts/user -d '{"user_id":"x","currency":"XYZ"}'
echo -n "дубль системного счёта:   "; curl -s -w " [%{http_code}]\n" -XPOST $BASE/accounts/system -d '{"currency":"USD"}'
echo -n "счёт не найден:           "; curl -s -w " [%{http_code}]\n" $BASE/accounts/nope
echo -n "битый JSON:               "; curl -s -w " [%{http_code}]\n" -XPOST $BASE/deposit -d '{bad'
