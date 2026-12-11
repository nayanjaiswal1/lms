## Scenario

ShopX ke SOC mein tumhari pehli morning shift hai. Raat mein aath alerts aaye. Pata karo kaunse
asli hain, kaunse noise, aur kya escalate karna hai.

```bash
cd ~/work
jq -c '{id,time,rule,host,user,src_ip}' alerts.jsonl
column -s, -t assets.csv
```

## Task 1: approved activity

[[lab-task:1]]

## Task 2: true positives

[[lab-task:2]]

## Task 3: ATT&CK

[[lab-task:3]]

## Task 4: priority

[[lab-task:4]]

## Task 5: note

[[lab-task:5]]
