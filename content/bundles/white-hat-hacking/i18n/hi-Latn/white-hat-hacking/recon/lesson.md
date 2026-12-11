## Engagement

Tumhare sandbox mein ShopX ka ek internal server `127.0.0.1` ke roop mein hai. Ye in scope hai.
Jo kuch bhi ye expose karta hai sab dhoondho.

```bash
cd ~/work
nmap -sT -p 1-10000 127.0.0.1
```

Ye kya karta hai: pehle 10,000 TCP ports ka poora connect scan. Tumhe 7681 pe apna lab terminal
bhi dikhega; use ignore karo.

## Task 1: open ports

[[lab-task:1]]

## Task 2: SSH version

[[lab-task:2]]

## Task 3: banner se CVE tak

[[lab-task:3]]

## Task 4: bina authentication ka Redis

[[lab-task:4]]

## Task 5: content discovery

[[lab-task:5]]

## Tumne abhi kya kiya

Standard internal-pentest loop: scan, banners nikaalo, versions ko CVEs se map karo, aur har us
service ko kuredo jise shayad password ki zaroorat nahi. In paanch findings mein se do (Redis,
backup folder) asli report mein high ya critical rate hoti.
