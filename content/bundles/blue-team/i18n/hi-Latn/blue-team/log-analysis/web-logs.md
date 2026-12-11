## Combined log format

```
198.51.100.23 - - [03/Dec/2026:03:00:01 +0530] "GET /product?id=1%27%20OR%201=1-- HTTP/1.1" 500 312 "-" "sqlmap/1.8"
 client IP          time                         request line                         status size referer user-agent
```

```bash
awk '{print $1}' access.log | sort | uniq -c | sort -rn | head        # top clients
awk '{print $9}' access.log | sort | uniq -c                          # status codes
awk -F'"' '{print $6}' access.log | sort | uniq -c | sort -rn         # user agents
grep -Ei "union|select|sleep\(|%27|\.\./|/etc/passwd" access.log      # injection aur traversal
```

## Pehchaanne laayak patterns

- **Scanners:** `/wp-admin`, `/.env`, `/phpmyadmin` ke sainkadon 404s.
- **SQL injection:** `'`, `UNION SELECT`, `SLEEP(`, 500 errors ki jhadi.
- **Path traversal:** `../`, `%2e%2e/`, `/etc/passwd`.
- **Web shell:** upload endpoint pe POST, phir ek nayi `.php` ya `.jsp` file pe `cmd=`,
  `exec=` parameters wale GETs aur 200 responses.
- **Credential stuffing:** bahut saare IPs se `/login` pe bahut saare POSTs, zyaadatar 401.

```knowledge-check
{"questions": [{"id": "bt-web-shell-q1", "type": "mcq", "prompt": "/admin/upload pe POST ke baad GET /uploads/img.php?cmd=whoami 200 lautata hai. Kya hua?", "options": [{"id": "a", "text": "SQL injection test"}, {"id": "b", "text": "DNS lookup"}, {"id": "c", "text": "Web shell upload karke commands chalane ke liye use hua"}, {"id": "d", "text": "Normal image upload"}], "correct": "c", "explanation": "Upload folder mein executable code aur command parameters matlab web shell (T1505.003)."}]}
```
