## Ek request aur ek response

HTTP TCP ke upar text hai (HTTP/1.1), TCP ke upar binary framing (HTTP/2) ya UDP ke upar QUIC
(HTTP/3). Matlab sabka ek hi hai:

```
GET /orders/42 HTTP/1.1
Host: api.shop.example
Authorization: Bearer eyJ...
Cookie: session=...

HTTP/1.1 200 OK
Content-Type: application/json
Set-Cookie: session=...; HttpOnly; Secure; SameSite=Lax
```

- **Methods:** GET padhna, POST banana/submit karna, PUT/PATCH update, DELETE.
- **Status codes:** 2xx success, 3xx redirect, 4xx tumhari galti (401 authenticated nahi,
  403 allowed nahi, 404 mila nahi, 429 dheere chalo), 5xx server ki galti.
- `Host` se ek IP kai sites serve kar sakta hai (virtual hosting).

```knowledge-check
{"questions": [{"id": "nho-http-status-q1", "type": "mcq", "prompt": "Kisi doosre user ka order maangne pe API 403 lautata hai. Iska matlab kya hai?", "options": [{"id": "a", "text": "Tum authenticated ho par us resource ki permission nahi hai"}, {"id": "b", "text": "Tum logged in nahi ho"}, {"id": "c", "text": "Order exist nahi karta"}, {"id": "d", "text": "Server crash ho gaya"}], "correct": "a", "explanation": "401 ka matlab tum kaun ho; 403 ka matlab mujhe pata hai tum kaun ho aur jawab hai nahi."}]}
```

## Security headers jo check karne laayak hain

```bash
curl -sI https://shop.example
```

| Header | Kisse bachata hai |
|--------|------------------|
| `Strict-Transport-Security` | HTTP pe downgrade / SSL stripping |
| `Content-Security-Policy` | XSS: kaunse scripts chal sakte hain |
| `X-Content-Type-Options: nosniff` | MIME confusion |
| `X-Frame-Options` / CSP `frame-ancestors` | clickjacking |
| cookie flags `HttpOnly; Secure; SameSite` | cookie chori aur CSRF |

Ye bhi dekho ki kya leak ho raha hai: `Server: nginx/1.18.0` aur `X-Powered-By: PHP/7.2`
attacker ko exact versions de dete hain jinke CVEs wo dhoondh sake.

```knowledge-check
{"questions": [{"id": "nho-http-hsts-q1", "type": "mcq", "prompt": "Strict-Transport-Security browser se kya karwata hai?", "options": [{"id": "a", "text": "Saare scripts block karna"}, {"id": "b", "text": "Server version chhupana"}, {"id": "c", "text": "Us site ke liye ek tay samay tak HTTPS use karna, chahe user http:// type kare"}, {"id": "d", "text": "Cookies encrypt karna"}], "correct": "c", "explanation": "HSTS wo pehli plain-HTTP request hata deta hai jiski SSL stripping attacks ko zaroorat hoti hai."}]}
```
