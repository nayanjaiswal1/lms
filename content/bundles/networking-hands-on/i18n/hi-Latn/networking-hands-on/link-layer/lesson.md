## Scenario

ShopX ke office LAN ke users bol rahe hain "internet slow hai aur kabhi kabhi bank ki site
certificate warning dikhati hai". Network team ne ek switch port ka traffic
`~/work/lan.pcap` mein capture kiya.

```bash
cd ~/work
tshark -r lan.pcap
```

## Task 1: ARP requests

[[lab-task:1]]

## Task 2: asli gateway

[[lab-task:2]]

## Task 3: spoofer

[[lab-task:3]]

## Task 4: VLAN tags

[[lab-task:4]]

## Task 5: fix

[[lab-task:5]]

## Certificate warning kyun aayi?

Attacker HTTPS intercept kar sakta tha par trusted certificate fake nahi kar sakta tha, isliye
browser ne warning di. TLS hi LAN pe man-in-the-middle ko dikhne laayak banata hai. Jo users
us warning ko click karke aage badh jaate hain, wahi ise khatarnaak banate hain.
