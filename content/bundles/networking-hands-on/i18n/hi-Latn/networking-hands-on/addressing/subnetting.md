## Kisi bhi subnet ke chaar numbers

Prefix wale address ke liye tumhe hamesha ye chahiye:

1. **Network address:** saare host bits 0 (subnet ko identify karta hai).
2. **Broadcast address:** saare host bits 1.
3. **Usable hosts:** 2^(host bits) - 2 (network aur broadcast reserved hain).
4. **Range:** network + 1 se broadcast - 1 tak.

**Block size** wala shortcut: jis octet mein prefix khatam hota hai, usme
block = 256 - us octet ki mask value.

Example: `10.20.37.130/26`

- /26 = 255.255.255.**192**, to aakhri octet mein block = 256 - 192 = **64**.
- Subnets 0, 64, 128, 192 pe shuru hote hain. 130 **128** wale mein aata hai.
- Network `10.20.37.128`, broadcast `10.20.37.191` (agla block 192, minus 1).
- Host bits = 32 - 26 = 6, to 2^6 - 2 = **62** usable hosts.

| Prefix | Mask | Addresses | Usable |
|--------|------|-----------|--------|
| /24 | 255.255.255.0 | 256 | 254 |
| /25 | 255.255.255.128 | 128 | 126 |
| /26 | 255.255.255.192 | 64 | 62 |
| /27 | 255.255.255.224 | 32 | 30 |
| /28 | 255.255.255.240 | 16 | 14 |
| /30 | 255.255.255.252 | 4 | 2 (point-to-point links) |
| /32 | 255.255.255.255 | 1 | ek akela host (firewall rules, routes) |

```knowledge-check
{ "questions": [
  { "id": "nho-subnet-calc-q1", "type": "mcq",
    "prompt": "172.16.5.70/27 ka broadcast address kya hai?",
    "options": [{"id":"a","text":"172.16.5.63"},{"id":"b","text":"172.16.5.127"},{"id":"c","text":"172.16.5.255"},{"id":"d","text":"172.16.5.95"}],
    "correct": "d",
    "explanation": "/27 ka block size 32 hai: subnets 0, 32, 64, 96. 70 64-95 mein hai, to broadcast .95 hai." }
] }
```

## Baantna aur membership check karna

`192.168.50.0/24` ko 4 barabar subnets mein baantne ke liye 2 bits udhaar lete hain: har ek /26,
block 64: `.0/26`, `.64/26`, `.128/26`, `.192/26`.

Host kisi subnet mein hai ya nahi? Subnet ke prefix se host ka network nikaalo aur
compare karo. Python ye ek line mein karta hai, aur scripts aur security tools
scope bhi aise hi check karte hain:

```bash
python3 -c "import ipaddress as i; print(i.ip_address('10.20.37.200') in i.ip_network('10.20.37.128/26'))"
python3 -c "import ipaddress as i; n=i.ip_network('10.20.37.130/26', strict=False); print(n, n.broadcast_address, n.num_addresses-2)"
python3 -c "import ipaddress as i; print(list(i.ip_network('192.168.50.0/24').subnets(new_prefix=26)))"
```

Pentesters isse scope ke andar rehte hain; firewall engineers isse aise rules likhte hain jo
galti se padosi ki range cover na kar dein.

```knowledge-check
{ "questions": [
  { "id": "nho-subnet-member-q1", "type": "mcq",
    "prompt": "Kya 10.20.37.200, 10.20.37.128/26 ke andar hai?",
    "options": [{"id":"a","text":"Haan - /26 poora aakhri octet cover karta hai"},{"id":"b","text":"Sirf agar gateway allow kare"},{"id":"c","text":"Nahi - wo subnet 10.20.37.191 pe khatam hota hai"},{"id":"d","text":"Haan - ye 10.20.37 se shuru hota hai"}],
    "correct": "c",
    "explanation": "10.20.37.128/26 .128 se .191 tak chalta hai; .200 agle block (.192/26) mein hai." }
] }
```

## IPv6 ki zaroori baatein

IPv6 addresses 128 bits ke hote hain, hex ke 8 groups mein likhe jaate hain:
`2001:0db8:0000:0000:0000:0000:0000:0001` chhota hoke `2001:db8::1` ban jaata hai (aage ke
zeros hatao, zero groups ki ek run ko `::` se collapse karo).

- Subnets lagbhag hamesha **/64** hote hain; broadcast nahi hota (multicast hota hai)
  aur normal design mein NAT nahi hota: har device ka global address ho sakta hai.
- `::1` loopback hai, `fe80::/10` link-local, `fc00::/7` unique local
  (private jaisa).
- Security trap: agar firewall sirf IPv4 filter karta hai aur hosts ke paas global
  IPv6 addresses hain, to wo poore khule hain. Hamesha dono stacks check karo.

```knowledge-check
{ "questions": [
  { "id": "nho-ipv6-q1", "type": "mcq",
    "prompt": "Server pe strict IPv4 firewall rules hain aur ek global IPv6 address bhi hai jiske koi IPv6 rules nahi. Risk kya hai?",
    "options": [{"id":"a","text":"Services IPv6 se reachable hain, IPv4 rules bypass ho jaate hain"},{"id":"b","text":"Kuch nahi, IPv6 default se encrypted hai"},{"id":"c","text":"IPv6 servers tak pahunch nahi sakta"},{"id":"d","text":"Sirf DNS pe asar hai"}],
    "correct": "a",
    "explanation": "Firewalls har protocol family ke liye alag hote hain. Unfiltered IPv6 audits mein classic gap hai." }
] }
```
