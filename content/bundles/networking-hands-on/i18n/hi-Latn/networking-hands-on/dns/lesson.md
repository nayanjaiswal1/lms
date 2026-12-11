## Scenario

Tumhe ShopX ke public DNS ko assess karne ki permission mili hai. `shopx.test` ka unka
name server tumhare sandbox mein `127.0.0.1:5353` pe chal raha hai. Har `dig` ko
`@127.0.0.1 -p 5353` chahiye.

```bash
cd ~/work
dig @127.0.0.1 -p 5353 shopx.test
```

## Task 1: A record

[[lab-task:1]]

## Task 2: MX

[[lab-task:2]]

## Task 3: SPF

[[lab-task:3]]

## Task 4: zone transfer

[[lab-task:4]]

## Task 5: leak

[[lab-task:5]]

Apni report mein likho: "AXFR ko secondary servers tak restrict karo aur internal
records ko sirf-internal zone mein le jao."
