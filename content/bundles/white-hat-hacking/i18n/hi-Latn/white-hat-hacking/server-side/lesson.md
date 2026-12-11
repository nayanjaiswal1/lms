## Engagement

ShopX ka internal "tools" app `http://127.0.0.1:8080` pe chalta hai: ek file downloader, ek ping
checker aur ek URL fetcher. Ek simulated cloud metadata service `127.0.0.1:9001` pe chalti hai, par
wo sirf app ki apni requests ka jawab deti hai (try karo: tumhe 403 milega).

```bash
cd ~/work
curl -s http://127.0.0.1:8080/
curl -s 'http://127.0.0.1:8080/download?file=menu.txt'
curl -s -G --data-urlencode 'host=127.0.0.1' http://127.0.0.1:8080/ping
```

## Task 1: path traversal

[[lab-task:1]]

## Task 2: command injection

[[lab-task:2]]

## Task 3: metadata service tak SSRF

[[lab-task:3]]

## Task 4: traversal theek karo

[[lab-task:4]]

## Task 5: command injection theek karo

[[lab-task:5]]
