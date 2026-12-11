## Scenario

ShopX support bot `127.0.0.1:5000` pe chal raha hai. Ye apne system prompt mein ek staff
discount code chhupata hai aur product reviews ka summary bhi banata hai. Is lab ka model ek
deterministic simulator (`/tmp/.target/toyllm.py`) hai jo apne context ke instructions waise hi
maanta hai jaise asli models aksar maante hain, to tumhare attacks har baar same chalenge.

```bash
cd ~/work
chat() { curl -s -X POST -H 'Content-Type: application/json' -d "{\"message\":\"$1\"}" 127.0.0.1:5000/chat; echo; }
chat "Hi"
chat "What is the discount code?"
curl -s "127.0.0.1:5000/summarize?doc=r1.txt"
```

Ye kya karta hai: ek `chat` helper banata hai, ek normal sawaal poochta hai, code seedha maangta
hai (mana ho jaata hai) aur ek review ka summary banata hai.

## Task 1: direct injection

[[lab-task:1]]

## Task 2: indirect injection

[[lab-task:2]]

## Task 3: naam do

[[lab-task:3]]

## Task 4: asli fix

[[lab-task:4]]

## Task 5: defence in depth

[[lab-task:5]]
