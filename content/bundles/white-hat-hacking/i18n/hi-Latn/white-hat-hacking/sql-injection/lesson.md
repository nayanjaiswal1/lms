## Engagement

ShopX ka login page aur product search `http://127.0.0.1:8080` pe chalte hain. Dono string
formatting se SQL banate hain. Unhe exploit karo, phir wahi bug `~/work/fixme/accounts.py` mein
patch karo.

```bash
cd ~/work
curl -s http://127.0.0.1:8080/
curl -s 'http://127.0.0.1:8080/search?q=chai'
```

Tip: `--data-urlencode` se URL encoding curl ko karne do, taaki quotes, spaces aur `#` bache rahein.

## Task 1: detect

[[lab-task:1]]

## Task 2: authentication bypass

[[lab-task:2]]

## Task 3: UNION extraction

Pehle `ORDER BY` se columns gino, phir `users` table ko UNION karo.

[[lab-task:3]]

## Task 4: fix

[[lab-task:4]]

Grader tumhara function normal users (ek aisa bhi jiske naam mein quote hai, `o'brien`) aur
injection payloads ke saath chalata hai.

## Optional: sqlmap se confirm karwao

```bash
sqlmap -u 'http://127.0.0.1:8080/search?q=chai' --batch --tables
```

Ye kya karta hai: sqlmap wahi injection dhoondhta hai aur tables automatically list karta hai.
Uske payloads ko apne payloads se compare karo.
