---
kind: lesson
stable_key: networking-hands-on/http-tls/http
course: networking-hands-on
section: http-tls
section_title: 'Chapter 6: HTTP and TLS'
section_position: 6
title: 'HTTP: Requests, Responses and Headers'
estimated_minutes: 25
source:
  - RFC 9110 HTTP Semantics
  - RFC 6797 HTTP Strict Transport Security
  - OWASP Secure Headers Project
---

## A request and a response

HTTP is text over TCP (HTTP/1.1), binary framing over TCP (HTTP/2) or QUIC
over UDP (HTTP/3). The meaning is the same:

```
GET /orders/42 HTTP/1.1
Host: api.shop.example
Authorization: Bearer eyJ...
Cookie: session=...

HTTP/1.1 200 OK
Content-Type: application/json
Set-Cookie: session=...; HttpOnly; Secure; SameSite=Lax
```

- **Methods:** GET read, POST create/submit, PUT/PATCH update, DELETE.
- **Status codes:** 2xx success, 3xx redirect, 4xx your fault (401 not
  authenticated, 403 not allowed, 404 not found, 429 slow down), 5xx server
  fault.
- `Host` lets one IP serve many sites (virtual hosting).

```knowledge-check
{
 "questions": [
  {
   "id": "nho-http-status-q1",
   "type": "mcq",
   "prompt": "An API returns 403 when you request another user's order. What does it mean?",
   "options": [
    {
     "id": "a",
     "text": "You are authenticated but not allowed to access that resource"
    },
    {
     "id": "b",
     "text": "You are not logged in"
    },
    {
     "id": "c",
     "text": "The order doesn't exist"
    },
    {
     "id": "d",
     "text": "The server crashed"
    }
   ],
   "correct": "a",
   "explanation": "401 means who are you; 403 means I know who you are and the answer is no."
  }
 ]
}
```

## Security headers worth checking

```bash
curl -sI https://shop.example
```

| Header | Protects against |
|--------|------------------|
| `Strict-Transport-Security` | downgrade to HTTP / SSL stripping |
| `Content-Security-Policy` | XSS: which scripts may run |
| `X-Content-Type-Options: nosniff` | MIME confusion |
| `X-Frame-Options` / CSP `frame-ancestors` | clickjacking |
| cookie flags `HttpOnly; Secure; SameSite` | cookie theft and CSRF |

Also look at what leaks: `Server: nginx/1.18.0` and `X-Powered-By: PHP/7.2`
hand an attacker the exact versions to look up CVEs for.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-http-hsts-q1",
   "type": "mcq",
   "prompt": "What does Strict-Transport-Security make the browser do?",
   "options": [
    {
     "id": "a",
     "text": "Block all scripts"
    },
    {
     "id": "b",
     "text": "Hide the server version"
    },
    {
     "id": "c",
     "text": "Use HTTPS for that site for a set time, even if the user types http://"
    },
    {
     "id": "d",
     "text": "Encrypt cookies"
    }
   ],
   "correct": "c",
   "explanation": "HSTS removes the plain-HTTP first request that SSL stripping attacks need."
  }
 ]
}
```
