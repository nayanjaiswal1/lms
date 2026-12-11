## Scenario

ShopX ka internal order API ek private CA ke certificates use karta hai. Tumhe do endpoints
check karne hain: `https://localhost:8443` aur `https://localhost:8444`.
CA certificate `~/work/ca.pem` hai.

```bash
cd ~/work
openssl x509 -in ca.pem -noout -subject
curl https://localhost:8443/
```

Ye kya karta hai: CA ka naam dikhata hai, phir fail hota hai, kyunki tumhara system abhi us
CA pe trust nahi karta.

## Task 1: issuer

[[lab-task:1]]

## Task 2: trusted fetch

[[lab-task:2]]

## Task 3: protocol version

[[lab-task:3]]

## Task 4: toota hua endpoint

[[lab-task:4]]

## Task 5: headers

[[lab-task:5]]
