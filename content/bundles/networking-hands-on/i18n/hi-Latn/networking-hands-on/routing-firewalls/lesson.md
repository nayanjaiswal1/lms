## Scenario

ShopX ka ek app server "aisi jagahon se reachable hai jahan se nahi hona chahiye". Tumhare paas
uski routing table, firewall rules aur office NAT router ke dono taraf liya gaya capture hai.

```bash
cd ~/work
cat routes.txt rules.v4
tshark -r nat.pcap
```

## Task 1: routing

[[lab-task:1]]

## Task 2: NAT

[[lab-task:2]]

## Task 3: audit

[[lab-task:3]]

## Task 4: default deny

[[lab-task:4]]

## Task 5: least privilege

[[lab-task:5]]

Asli server pe tum file ko console session se `iptables-restore < rules.v4` se load karoge,
taaki ek galti tumhe SSH se bahar lock na kar de.
