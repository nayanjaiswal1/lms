## Host discovery aur port states

Active scanning target ko packets bhejti hai: hamesha sirf scope ke andar.

```bash
nmap -sn 10.10.0.0/24            # kaunse hosts up hain (ping sweep, port scan nahi)
nmap 10.10.0.7                   # top 1000 TCP ports
nmap -p- 10.10.0.7               # saare 65535 TCP ports
nmap -p 22,80,443 10.10.0.7      # khaas ports
```

nmap har port ko aise report karta hai:

- **open:** kisi ne connection accept kiya. Ye attack surface hai.
- **closed:** host ne TCP RST se jawab diya: reachable hai, koi sun nahi raha.
- **filtered:** koi jawab nahi: firewall ne probe drop kar diya.

```knowledge-check
{"questions": [{"id": "whh-nmap-states-q1", "type": "mcq", "prompt": "nmap port 3306 ko 'filtered' dikhata hai. Iska matlab kya hai?", "options": [{"id": "a", "text": "MySQL chal raha hai aur connections accept kar raha hai"}, {"id": "b", "text": "Host ne RST bheja, koi nahi sun raha"}, {"id": "c", "text": "Koi reply nahi aaya - kisi cheez (aksar firewall) ne probe drop kar diya"}, {"id": "d", "text": "Port open hai par password chahiye"}], "correct": "c", "explanation": "Filtered matlab khamoshi. Closed matlab saaf RST. Open matlab service ne jawab diya."}]}
```

## Scan types

| Flag | Naam | Kaise | Root chahiye |
|------|------|-----|------------|
| `-sS` | SYN (half-open) | SYN bhejta hai, SYN-ACK padhta hai, RST bhejta hai, kabhi poora nahi karta | haan |
| `-sT` | Connect | OS ke through poora TCP handshake | nahi |
| `-sU` | UDP | UDP probes bhejta hai; slow, bahut results "open\|filtered" | haan |
| `-sV` | Version detection | har open port se baat karke responses match karta hai | nahi |
| `-O` | OS detection | TTL, window size, options ka fingerprint | haan |
| `-sC` | Default scripts | NSE scripts: banners, titles, anon FTP, wagairah | nahi |
| `-A` | Aggressive | `-sV -sC -O` plus traceroute | haan |

Asli engagement pe ek typical first pass:

```bash
sudo nmap -sS -p- --min-rate 2000 -oA full 10.10.0.7     # har port, fast
sudo nmap -sV -sC -p 22,80,6379 -oA detail 10.10.0.7     # jo open hai uspe gehri nazar
sudo nmap -sU --top-ports 50 10.10.0.7                    # UDP mat bhoolo (DNS, SNMP, TFTP)
```

`-oA` normal, XML aur grepable output save karta hai: scan output hamesha saboot ke roop mein
rakho. Is course ke sandbox mein tumhare paas root nahi hai, to tum `-sT` use karoge.

```knowledge-check
{"questions": [{"id": "whh-nmap-types-q1", "type": "mcq", "prompt": "Tum bina root ke Linux box pe ho aur open TCP ports scan karne hain. Kaunsa scan chalega?", "options": [{"id": "a", "text": "-sS"}, {"id": "b", "text": "-sT"}, {"id": "c", "text": "-sU"}, {"id": "d", "text": "-O"}], "correct": "b", "explanation": "-sT normal connect() call use karta hai, jo koi bhi user kar sakta hai. SYN, UDP aur OS scans ko raw sockets chahiye, yaani root."}]}
```

## Speed, shor aur Nmap Scripting Engine

Timing templates `-T0` (paranoid) se `-T5` (insane) tak speed ko stealth aur reliability ke
badle mein deti hain; internal networks pe `-T4` common choice hai. Poora, fast scan shor machata
hai: IDS products use turant flag karte hain. Red teamers dheere chalte hain; pentesters ko aam
taur pe zaroorat nahi padti.

**Nmap Scripting Engine (NSE)** mein 600+ scripts hain:

```bash
nmap --script http-enum,http-title -p 80 10.10.0.7
nmap --script smb-enum-shares,smb-os-discovery -p 445 10.10.0.20
nmap --script vuln -p 80,443 10.10.0.7           # known-vulnerability checks
ls /usr/share/nmap/scripts | grep ftp
```

```knowledge-check
{"questions": [{"id": "whh-nmap-nse-q1", "type": "mcq", "prompt": "Engagement ke dauraan scans -oA se kyun save karte hain?", "options": [{"id": "a", "text": "Scan fast ho jaata hai"}, {"id": "b", "text": "Ye report ka saboot hai aur baad mein tools se results dobara parse kar sakte ho"}, {"id": "c", "text": "Scan IDS se chhup jaata hai"}, {"id": "d", "text": "-sV ke liye zaroori hai"}], "correct": "b", "explanation": "Saved output saabit karta hai ki tumne kya aur kab dekha, aur XML doosre tools ko feed hota hai. Jo scan save nahi kiya, wo samjho hua hi nahi."}]}
```
