## Security walon ko layers ki parwah kyun?

Har attack aur har defence kisi ek layer pe rehta hai. ARP spoofing layer 2 ka
attack hai. IP spoofing layer 3. SYN flood layer 4. SQL injection layer 7.
Jo firewall sirf layer 3 aur 4 samajhta hai, wo HTTPS request ke andar chhupi
SQL injection ko dekh hi nahi sakta. Jab koi bole "ye L7 problem hai", to wo
bata raha hai ki kaunse tools kaam aayenge aur kaunse nahi.

Matlab layer model exam ka rattafication nahi hai. Ye wo naksha hai jisse tum
poochte ho: *ye traffic kahan hai, ise kaun dekh sakta hai, aur kaun badal sakta hai?*

## OSI model: saat layers

OSI model networking ko saat kaamon mein baant deta hai. Har layer sirf apne
upar aur neeche wali layer se baat karti hai.

| # | Layer | Kaam | Examples | Unit |
|---|-------|------|----------|------|
| 7 | Application | Program kya kehna chahta hai | HTTP, DNS, SSH, SMTP | message |
| 6 | Presentation | Encoding, encryption | TLS (lagbhag), UTF-8, JPEG | |
| 5 | Session | Baatcheet chalu rakhna | RPC sessions, TLS sessions | |
| 4 | Transport | Process se process tak, ports | TCP, UDP | segment / datagram |
| 3 | Network | Ek network se doosre tak, host se host | IP, ICMP | packet |
| 2 | Data link | Local network pe ek hop se agle hop tak | Ethernet, Wi-Fi, ARP | frame |
| 1 | Physical | Taar ya radio pe bits | cable, fibre, radio | bits |

Yaad rakhne ka trick, upar se neeche: **A**ll **P**eople **S**eem **T**o
**N**eed **D**ata **P**rocessing.

```knowledge-check
{ "questions": [
  { "id": "nho-layers-osi-q1", "type": "mcq",
    "prompt": "Attacker switch ko galat bata deta hai ki kaunsa MAC kis IP ka hai (ARP spoofing). Ye kis OSI layer pe attack hai?",
    "options": [{"id":"a","text":"Layer 2, data link"},{"id":"b","text":"Layer 3, network"},{"id":"c","text":"Layer 4, transport"},{"id":"d","text":"Layer 7, application"}],
    "correct": "a",
    "explanation": "ARP local link pe IP ko MAC se jodta hai. MAC aur frames layer 2 ki cheezein hain." }
] }
```

## TCP/IP model: internet asal mein yahi chalata hai

Real systems chaar layer wala simple TCP/IP model follow karte hain. OSI ki
5-7 milke "application" ban jaati hain, aur 1-2 milke "link".

| TCP/IP layer | OSI layers | Kahan rehti hai |
|--------------|-----------|-----------------|
| Application | 5, 6, 7 | tumhara program (browser, curl, nginx) |
| Transport | 4 | operating system ka kernel |
| Internet | 3 | kernel |
| Link | 1, 2 | network card driver aur hardware |

Security ke liye aakhri column bahut important hai. Jo kernel mein hai (TCP, IP)
wo machine ke har program ka shared hai. Jo application mein hai wo sirf us
program ka. Kernel ke TCP stack mein bug = sab pe asar. Ek web app mein bug =
sirf us app pe.

Log ab bhi "layer 7", "layer 4" OSI numbers se bolte hain, chahe baat TCP/IP
ki ho rahi ho. Dono bhasha seekh lo.

```knowledge-check
{ "questions": [
  { "id": "nho-layers-tcpip-q1", "type": "mcq",
    "prompt": "TCP/IP model mein kaunsi layer application nahi, balki OS kernel handle karta hai?",
    "options": [{"id":"a","text":"Application"},{"id":"b","text":"Transport"},{"id":"c","text":"Presentation"},{"id":"d","text":"Session"}],
    "correct": "b",
    "explanation": "TCP aur UDP kernel mein rehte hain. Presentation aur session sirf OSI ki layers hain jo application mein mil jaati hain." }
] }
```

## Ek request ko stack mein neeche aur upar follow karo

Tumne type kiya `curl http://shop.example/menu`. Hota kya hai:

1. **Application:** curl text banata hai `GET /menu HTTP/1.1 ...`.
2. **Transport:** kernel use TCP segment mein lapet deta hai: source port
   51544, destination port 80, sequence numbers.
3. **Internet:** phir IP packet mein: source 192.168.1.23, destination
   203.0.113.80.
4. **Link:** network card use Ethernet frame mein lapetta hai: source MAC
   laptop ka, destination MAC **router** ka (server ka nahi).
5. Bits card se nikal jaate hain.

Raaste ka har router Ethernet frame utaarta hai, IP header dekhta hai, agla hop
decide karta hai, aur agle hop ke liye *naya* frame lagata hai. Server aakhir
mein layer 7 tak sab khol deta hai aur nginx `GET` line padhta hai.

Chapter ke lab mein tum yahi cheez ek real capture file mein dekhoge.

```knowledge-check
{ "questions": [
  { "id": "nho-layers-path-q1", "type": "mcq",
    "prompt": "Tumhara laptop teen router door ek web server ko packet bhejta hai. Kaunsa header poore raaste same destination value rakhta hai?",
    "options": [{"id":"a","text":"Ethernet destination MAC"},{"id":"b","text":"IP destination address"},{"id":"c","text":"Dono same rehte hain"},{"id":"d","text":"Koi bhi same nahi rehta"}],
    "correct": "b",
    "explanation": "IP destination end-to-end hai. Ethernet frame har hop pe naye MACs ke saath dobara banta hai. (NAT IP badal sakta hai, wo chapter 7 mein.)" }
] }
```
