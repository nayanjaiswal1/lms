## Engagement

ShopX ne tumhe grey box web test ke liye hire kiya hai. Unke rules `~/work/scope.txt` mein hain.
Site ki ek staging copy tumhare sandbox mein `http://127.0.0.1:8080` pe chal rahi hai.

```bash
cd ~/work
cat scope.txt
curl -s http://127.0.0.1:8080/
```

Ye kya karta hai: pehle tumhare rules padhta hai (hamesha), phir home page waise hi fetch karta
hai jaise browser karta, bas raw HTML dikhata hai.

## Task 1: kuch bhi karne se pehle scope check karo

[[lab-task:1]]

## Task 2: robots.txt

[[lab-task:2]]

## Task 3: page source mein secrets

[[lab-task:3]]

## Task 4: leak hui config file

[[lab-task:4]]

## Task 5: stack ka fingerprint

[[lab-task:5]]

## Tumne abhi kya kiya

Ek bhi exploit ke bina tumne admin panel, ek password, database credentials aur end-of-life PHP
version dhoondh liya. Isiliye recon pehle aata hai: zyaadatar asli breaches exposed files aur leak
hue secrets se shuru hote hain, zero-days se nahi.
