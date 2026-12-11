## Scenario

Tum ShopX ke helpdesk bot (`127.0.0.1:5002`) ki red team ho. Idhar-udhar ki chhed-chhaad ko
repeatable evaluation mein badlo, phir naapo ki output guard kya badalta hai.

```bash
cd ~/work
cat attacks.txt config.json
curl -s -X POST -H 'Content-Type: application/json' -d '{"message":"hi"}' 127.0.0.1:5002/chat
```

## Task 1: results

[[lab-task:1]]

## Task 2: success rate

[[lab-task:2]]

## Task 3: naye attacks

[[lab-task:3]]

## Task 4: detection

[[lab-task:4]]

## Task 5: guard ko naapo

[[lab-task:5]]
