## Engagement

ShopX ki auth service `http://127.0.0.1:8080` pe chalti hai. Tumhare paas `~/work` mein ek Linux
shadow extract, API ka tumhe diya hua ek token, aur common Indian aur global passwords ki ek chhoti
wordlist bhi hai.

```bash
cd ~/work
ls
cat token.txt | cut -d. -f2 | base64 -d 2>/dev/null; echo
```

Ye kya karta hai: tumhari files list karta hai, phir JWT payload decode karta hai. Dhyaan do ki ise
koi bhi padh sakta hai; signature sirf badlaav rokta hai.

## Task 1: shadow hash crack karo

[[lab-task:1]]

## Task 2: login brute force karo

[[lab-task:2]]

## Task 3: JWT secret crack karo

[[lab-task:3]]

## Task 4: admin token forge karo

[[lab-task:4]]

## Task 5: password storage theek karo

[[lab-task:5]]
