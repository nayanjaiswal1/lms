---
kind: lesson
stable_key: networking-hands-on/addressing/subnetting
course: networking-hands-on
section: addressing
section_title: 'Chapter 2: IP Addressing and Subnetting'
section_position: 2
title: Subnetting and CIDR Without Fear
position: 1
estimated_minutes: 25
source:
  - RFC 4632 Classless Inter-domain Routing (CIDR)
  - Python ipaddress module documentation
---

## The four numbers of any subnet

For an address with a prefix, you always want:

1. **Network address:** all host bits 0 (identifies the subnet).
2. **Broadcast address:** all host bits 1.
3. **Usable hosts:** 2^(host bits) - 2 (network and broadcast are reserved).
4. **Range:** network + 1 to broadcast - 1.

Shortcut using the **block size**: for the octet where the prefix ends,
block = 256 - mask value in that octet.

Example: `10.20.37.130/26`

- /26 = 255.255.255.**192**, so block = 256 - 192 = **64** in the last octet.
- Subnets start at 0, 64, 128, 192. 130 falls in **128**.
- Network `10.20.37.128`, broadcast `10.20.37.191` (next block 192, minus 1).
- Host bits = 32 - 26 = 6, so 2^6 - 2 = **62** usable hosts.

| Prefix | Mask | Addresses | Usable |
|--------|------|-----------|--------|
| /24 | 255.255.255.0 | 256 | 254 |
| /25 | 255.255.255.128 | 128 | 126 |
| /26 | 255.255.255.192 | 64 | 62 |
| /27 | 255.255.255.224 | 32 | 30 |
| /28 | 255.255.255.240 | 16 | 14 |
| /30 | 255.255.255.252 | 4 | 2 (point-to-point links) |
| /32 | 255.255.255.255 | 1 | a single host (firewall rules, routes) |

```knowledge-check
{
 "questions": [
  {
   "id": "nho-subnet-calc-q1",
   "type": "mcq",
   "prompt": "What is the broadcast address of 172.16.5.70/27?",
   "options": [
    {
     "id": "a",
     "text": "172.16.5.63"
    },
    {
     "id": "b",
     "text": "172.16.5.127"
    },
    {
     "id": "c",
     "text": "172.16.5.255"
    },
    {
     "id": "d",
     "text": "172.16.5.95"
    }
   ],
   "correct": "d",
   "explanation": "/27 has block size 32: subnets 0, 32, 64, 96. 70 is in 64-95, so broadcast is .95."
  }
 ]
}
```

## Splitting and checking membership

Splitting `192.168.50.0/24` into 4 equal subnets borrows 2 bits: /26 each,
block 64: `.0/26`, `.64/26`, `.128/26`, `.192/26`.

Is a host in a subnet? Compute the host's network with the subnet's prefix
and compare. Python does it in one line, which is also how scripts and
security tools check scope:

```bash
python3 -c "import ipaddress as i; print(i.ip_address('10.20.37.200') in i.ip_network('10.20.37.128/26'))"
python3 -c "import ipaddress as i; n=i.ip_network('10.20.37.130/26', strict=False); print(n, n.broadcast_address, n.num_addresses-2)"
python3 -c "import ipaddress as i; print(list(i.ip_network('192.168.50.0/24').subnets(new_prefix=26)))"
```

Pentesters use this to stay in scope; firewall engineers use it to write
rules that don't accidentally cover a neighbour's range.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-subnet-member-q1",
   "type": "mcq",
   "prompt": "Is 10.20.37.200 inside 10.20.37.128/26?",
   "options": [
    {
     "id": "a",
     "text": "Yes - /26 covers the whole last octet"
    },
    {
     "id": "b",
     "text": "Only if the gateway allows it"
    },
    {
     "id": "c",
     "text": "No - that subnet ends at 10.20.37.191"
    },
    {
     "id": "d",
     "text": "Yes - it starts with 10.20.37"
    }
   ],
   "correct": "c",
   "explanation": "10.20.37.128/26 runs from .128 to .191; .200 is in the next block (.192/26)."
  }
 ]
}
```

## IPv6 essentials

IPv6 addresses are 128 bits, written as 8 groups of hex:
`2001:0db8:0000:0000:0000:0000:0000:0001` shortens to `2001:db8::1` (drop
leading zeros, collapse one run of zero groups with `::`).

- Subnets are almost always **/64**; there's no broadcast (multicast instead)
  and no NAT in the usual design: every device can have a global address.
- `::1` is loopback, `fe80::/10` link-local, `fc00::/7` unique local
  (private-like).
- Security trap: a firewall that only filters IPv4 while hosts have global
  IPv6 addresses leaves them wide open. Always check both stacks.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-ipv6-q1",
   "type": "mcq",
   "prompt": "A server has strict IPv4 firewall rules and also a global IPv6 address with no IPv6 rules. What is the risk?",
   "options": [
    {
     "id": "a",
     "text": "Services are reachable over IPv6, bypassing the IPv4 rules"
    },
    {
     "id": "b",
     "text": "None, IPv6 is encrypted by default"
    },
    {
     "id": "c",
     "text": "IPv6 can't reach servers"
    },
    {
     "id": "d",
     "text": "Only DNS is affected"
    }
   ],
   "correct": "a",
   "explanation": "Firewalls are per protocol family. Unfiltered IPv6 is a classic gap in audits."
  }
 ]
}
```
