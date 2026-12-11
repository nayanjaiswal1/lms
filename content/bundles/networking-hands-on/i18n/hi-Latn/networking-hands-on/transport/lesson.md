## Scenario

Kisi ne ShopX ke database server `10.0.5.80` ko probe kiya, aur network team ne packets
`~/work/probe.pcap` mein save kiye. Pata karo prober ne kya seekha, phir apna ek port
kholo aur use host ki nazar se dekho.

```bash
cd ~/work
tshark -r probe.pcap
```

## Task 1: open

[[lab-task:1]]

## Task 2: closed

[[lab-task:2]]

## Task 3: filtered

[[lab-task:3]]

## Task 4: retransmissions

[[lab-task:4]]

## Task 5: server bano

[[lab-task:5]]

```bash
ss -tln
nc -vz 127.0.0.1 9090
```

Ye kya karta hai: listening sockets dikhata hai (tumhara 9090 wahan hai) aur us se waise hi
connect karta hai jaise scanner karta.
