## Engagement

ShopX ka internal notes app `http://127.0.0.1:8080` pe chalta hai. Tumhare paas ek normal account
hai: `priya` / `chai4ever`.

```bash
cd ~/work
curl -s http://127.0.0.1:8080/
curl -s -c /tmp/jar -d username=priya -d password=chai4ever http://127.0.0.1:8080/login
curl -s -b /tmp/jar http://127.0.0.1:8080/api/notes/2
```

Ye kya karta hai: endpoint list padhta hai, login karke session cookie `/tmp/jar` mein save karta
hai, aur us cookie se tumhara apna note padhta hai.

## Task 1: IDOR

[[lab-task:1]]

## Task 2: stored XSS

[[lab-task:2]]

## Task 3: CSRF proof of concept

[[lab-task:3]]

## Task 4: XSS theek karo

[[lab-task:4]]

## Task 5: IDOR theek karo

[[lab-task:5]]
