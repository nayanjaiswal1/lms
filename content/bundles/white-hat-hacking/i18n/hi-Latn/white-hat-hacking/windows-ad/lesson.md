## Engagement

ShopX pe assumed-breach test ke dauraan client ke SOC ne test window ke liye ek domain controller ka
Security log (`~/work/security-events.jsonl`) aur service accounts ki inventory
(`~/work/svc-accounts.csv`) export ki. Unhe dikhao ki unke apne logs mein activity kaisi dikhti hai,
aur kaunse accounts pehle theek karne hain.

```bash
cd ~/work
head -3 security-events.jsonl | jq .
jq -r '.EventID' security-events.jsonl | sort | uniq -c
```

Ye kya karta hai: pehle events ko sundar format mein print karta hai, phir ID ke hisaab se events
ginta hai taaki pata chale file mein kya hai.

## Task 1: passwords kisne spray kiye?

[[lab-task:1]]

## Task 2: kaunsa account gira?

[[lab-task:2]]

## Task 3: Kerberoasting

[[lab-task:3]]

## Task 4: service accounts ko prioritise karo

[[lab-task:4]]

## Task 5: remediation plan

[[lab-task:5]]
