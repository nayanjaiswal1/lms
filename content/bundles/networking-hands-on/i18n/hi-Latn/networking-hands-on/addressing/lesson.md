## Scenario

ShopX ka office network apne servers ke liye `10.20.37.128/26` use karta hai, aur ek nayi
branch ko `192.168.50.0/24` chaar barabar subnets mein baant ke chahiye. Har jawab pehle haath se
nikaalo, phir Python ke `ipaddress` module se check karo.

```bash
cd ~/work
cat hosts.txt
python3 -c "import ipaddress as i; print(i.ip_network('10.20.37.0/24').netmask)"
```

## Task 1: network address

[[lab-task:1]]

## Task 2: broadcast address

[[lab-task:2]]

## Task 3: usable hosts

[[lab-task:3]]

## Task 4: membership

[[lab-task:4]]

## Task 5: baantna

[[lab-task:5]]
