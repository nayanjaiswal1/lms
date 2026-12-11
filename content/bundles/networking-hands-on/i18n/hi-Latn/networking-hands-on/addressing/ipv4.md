## IPv4 address 32 bits ka hota hai

`192.168.1.23` chaar **octets** (har ek 8 bits) hain, decimal mein likhe hue:

```
192      .168      .1        .23
11000000 .10101000 .00000001 .00010111
```

Isse lagbhag 4.3 billion addresses bante hain, jo internet ke devices se kaafi kam hain.
Isiliye private ranges aur NAT exist karte hain.

Har address ke do hisse hote hain: **network** part (kaunsa network) aur
**host** part (us network pe kaunsa device). **Prefix length** (`/24`) ya
**subnet mask** (`255.255.255.0`) batata hai ki batwara kahan hai.

```knowledge-check
{ "questions": [
  { "id": "nho-ipv4-bits-q1", "type": "mcq",
    "prompt": "192.168.1.23/24 mein kaunsa hissa network ko identify karta hai?",
    "options": [{"id":"a","text":"192"},{"id":"b","text":"1.23"},{"id":"c","text":"192.168.1"},{"id":"d","text":"23"}],
    "correct": "c",
    "explanation": "/24 ka matlab pehle 24 bits (teen octets) network hain; aakhri octet host hai." }
] }
```

## Special ranges jo pehchaanne aane chahiye

| Range | Kaam |
|-------|------|
| `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` | **private** (RFC 1918): internet pe kabhi route nahi hote |
| `127.0.0.0/8` | loopback: yahi machine |
| `169.254.0.0/16` | link-local: DHCP ka jawab nahi aaya (aur 169.254.169.254 pe cloud metadata service) |
| `100.64.0.0/10` | carrier-grade NAT (ISPs, Tailscale) |
| `0.0.0.0` | server bind karte waqt "koi bhi address"; source mein "unknown" |
| `255.255.255.255` | local network pe broadcast |
| `192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24` | documentation examples |
| `224.0.0.0/4` | multicast |

Security ke liye matlab: `0.0.0.0` pe bound server har interface pe sunta hai,
public wale bhi; `127.0.0.1` pe bound ho to sirf locally reachable hai.
Kaafi breaches bas itne hain: database `0.0.0.0` pe bound aur cloud firewall khula chhoda hua.

```knowledge-check
{ "questions": [
  { "id": "nho-ipv4-ranges-q1", "type": "mcq",
    "prompt": "Kaunsa address private (RFC 1918) address hai?",
    "options": [{"id":"a","text":"8.8.8.8"},{"id":"b","text":"172.20.5.9"},{"id":"c","text":"172.32.5.9"},{"id":"d","text":"100.64.1.1"}],
    "correct": "b",
    "explanation": "172.16.0.0/12 172.16.0.0 se 172.31.255.255 tak hai. 172.32 bahar hai; 100.64/10 carrier-grade NAT hai, RFC 1918 nahi." }
] }
```

## Ek paragraph mein NAT

Tumhare ghar ke router ke paas ek public IP hai. Uske peeche devices ke paas private IPs hain.
**NAT** (network address translation) bahar jaate packets ka source address (aur port)
public IP mein badal deta hai aur mapping yaad rakhta hai taaki replies sahi device pe wapas jaayein.
Side effect: NAT ke peeche wale devices bahar se reach nahi hote jab tak tum
**port-forward** na karo. NAT firewall nahi hai, par internal addressing chhupa deta hai;
chapter 7 mein aur gehraai mein jaayenge.

```knowledge-check
{ "questions": [
  { "id": "nho-ipv4-nat-q1", "type": "mcq",
    "prompt": "Ghar ke network mein 192.168.1.50 pe web server internet se reachable hona chahiye. Router pe kya chahiye?",
    "options": [{"id":"a","text":"Subnet mask ko /32 kar do"},{"id":"b","text":"Public IP ke port se 192.168.1.50 tak port forward"},{"id":"c","text":"Kuch nahi, private addresses routable hain"},{"id":"d","text":"192.168.1.50 ka DNS record kaafi hai"}],
    "correct": "b",
    "explanation": "Inbound connections sirf router ke public IP tak pahunchte hain; port forward unhe internal host tak map karta hai." }
] }
```
