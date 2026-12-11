## Encapsulation: lifafe ke andar lifafa

Har layer upar wali layer se mila data leti hai aur uske aage apna **header** jod deti hai.
Socho ek chitthi lifafe mein, lifafa courier bag mein, aur bag truck mein.

```
+----------+---------+---------+----------------------+-----+
| Ethernet | IP      | TCP     | HTTP data            | FCS |
| 14 bytes | 20 bytes| 20 bytes| "GET /menu HTTP/1.1" | 4 B |
+----------+---------+---------+----------------------+-----+
  layer 2    layer 3   layer 4       layer 7          layer 2 trailer
```

- **Ethernet header:** destination MAC, source MAC, EtherType (0x0800 matlab
  "andar IPv4 hai", 0x86DD matlab IPv6, 0x0806 matlab ARP).
- **IP header:** version, TTL, protocol (6 = TCP, 17 = UDP, 1 = ICMP), source
  aur destination IP.
- **TCP header:** source port, destination port, sequence aur acknowledgement
  numbers, flags (SYN, ACK, FIN, RST, PSH).

Har header mein ek field hota hai jo batata hai ki aage kya aayega: EtherType bolta hai "IP",
IP ka protocol field bolta hai "TCP", TCP port bolta hai "shayad HTTP". Isi chain se
Wireshark aur tshark packet decode karte hain, aur IDS ko pata chalta hai ki kahan dekhna hai.

```knowledge-check
{ "questions": [
  { "id": "nho-encap-headers-q1", "type": "mcq",
    "prompt": "IPv4 header mein kaunsa field receiver ko batata hai ki payload TCP hai, UDP hai ya ICMP?",
    "options": [{"id":"a","text":"TTL"},{"id":"b","text":"Protocol"},{"id":"c","text":"EtherType"},{"id":"d","text":"Destination port"}],
    "correct": "b",
    "explanation": "IP ka protocol field (6 TCP, 17 UDP, 1 ICMP) agle header ka naam batata hai. EtherType yahi kaam ek layer neeche, Ethernet header mein karta hai." }
] }
```

## TTL: packet marte kaise hain, aur traceroute kaise chalta hai

IP header mein **TTL** (time to live) hota hai. Har router isme se 1 ghata deta hai. 0 hone pe
router packet drop kar deta hai aur ICMP "time exceeded" message wapas bhejta hai.
Isse packets hamesha ke liye loop mein nahi ghoomte.

Security mein do use:

- **traceroute** TTL 1, 2, 3... wale packets bhejta hai aur "time exceeded"
  replies jama karta hai. Isse raste ka har router map ho jaata hai.
- **OS fingerprinting:** Linux TTL 64 se shuru karta hai, Windows 128 se, kaafi network
  devices 255 se. TTL 52 ke saath aayi reply shayad 12 hops door ke Linux box se aayi hai.
  nmap jaise tools ise ek clue ki tarah use karte hain.

```knowledge-check
{ "questions": [
  { "id": "nho-encap-ttl-q1", "type": "mcq",
    "prompt": "Server ki reply TTL 116 ke saath aati hai. Sabse achha guess kya hai?",
    "options": [{"id":"a","text":"52 hops door Linux host"},{"id":"b","text":"Lagbhag 12 hops door Windows host"},{"id":"c","text":"139 hops door router"},{"id":"d","text":"TTL sender ke baare mein kuch nahi batata"}],
    "correct": "b",
    "explanation": "Windows 128 se shuru hota hai; 128 - 116 = 12 hops. 64 se shuru hone wala Linux kabhi 116 ke saath nahi pahunch sakta." }
] }
```

## MTU aur fragmentation

**MTU** (maximum transmission unit) wo sabse bada IP packet hai jo ek link le ja sakta hai.
Ethernet ka 1500 bytes hai. Usme se 20 bytes IP aur 20 bytes TCP nikaalo to
classic **MSS** (maximum segment size) milta hai: har TCP segment mein 1460 bytes data.

Agar packet link ke MTU se bada hai, to IPv4 use tukdon mein **fragment** kar sakta hai,
jo destination pe wapas jode jaate hain. Fragmentation ki security history lambi hai:

- **Evasion:** attack string ko fragments mein baant dena taaki naive IDS
  use kabhi poora dekh hi na paaye.
- **Teardrop / overlapping fragments:** galat offsets jinse purane kernels crash ho jaate the.

Modern stacks **Path MTU Discovery** se fragmentation se bachte hain: wo
"don't fragment" bit set karte hain, aur jab router ICMP "fragmentation needed" lautata hai
to packet size chhota kar dete hain. Firewall pe *saara* ICMP block karne se ye toot jaata hai:
connection theek se khulta hai par bade transfers pe atak jaata hai. Isliye
"saara ICMP block kar do" buri salah hai.

```knowledge-check
{ "questions": [
  { "id": "nho-encap-mtu-q1", "type": "mcq",
    "prompt": "Firewall change ke baad SSH login chal raha hai par VPN pe badi files copy karna atak jaata hai. Sabse pehle kis cheez pe shak karoge?",
    "options": [{"id":"a","text":"DNS toota hua hai"},{"id":"b","text":"ICMP 'fragmentation needed' block ho raha hai, jisse Path MTU Discovery toot gaya"},{"id":"c","text":"TCP handshake fail ho raha hai"},{"id":"d","text":"Server ki disk bhar gayi hai"}],
    "correct": "b",
    "explanation": "Chhote packets fit ho jaate hain, bade wale tunnel ke chhote MTU se bade hain. ICMP signal ke bina sender kabhi packet chhota nahi karta, to wo chupchaap drop ho jaate hain." }
] }
```
