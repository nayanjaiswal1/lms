## Captures saboot hote hain

**pcap** file packets ki recording hai. Incident responders sabse pehle yahi maangte hain,
pentesters clear text mein jaate credentials dhoondhne ke liye traffic capture karte hain, aur
network engineers "network ki galti hai ya app ki?" wali behas khatam karne ke liye inhe use karte hain.

Inhe padhne ke do tarah ke tools hain:

- **tcpdump:** chhota sa, har Linux server pe milta hai. **Capture filters** (BPF) use karta hai.
- **Wireshark / tshark:** gehre protocol decoders. tshark GUI ke bina Wireshark hai,
  terminal ke liye perfect. **Display filters** use karta hai.

Live traffic capture karne ke liye root ya special capabilities chahiye. Is course ke
labs mein captures pehle se recorded milte hain, aur real investigations bhi aise hi
chalti hain: koi capture karta hai, tum analyse karte ho.

```bash
tcpdump -r capture.pcap -n              # file padho, DNS lookup nahi
tcpdump -r capture.pcap -n 'tcp port 80'
tshark  -r capture.pcap                 # har packet ki ek summary line
tshark  -r capture.pcap -V -c 1         # pehle packet ka har field
```

Investigation ke dauraan tcpdump ke saath hamesha `-n` lagao: reverse DNS lookups slow hote hain
aur agar attacker apna DNS server dekh raha hai to use pata chal sakta hai.

```knowledge-check
{ "questions": [
  { "id": "nho-capt-tools-q1", "type": "mcq",
    "prompt": "Incident ke dauraan tcpdump se capture padhte waqt -n kyun lagate hain?",
    "options": [{"id":"a","text":"Ye TLS decrypt karta hai"},{"id":"b","text":"Ye reverse DNS lookups rokta hai, jo slow hain aur us DNS ko control karne wale attacker ko alert kar sakte hain"},{"id":"c","text":"Ye packet numbers dikhata hai"},{"id":"d","text":"Files padhne ke liye ye zaroori hai"}],
    "correct": "b",
    "explanation": "-n ke bina tcpdump har IP ko naam mein resolve karta hai, aur attacker IPs ki DNS queries un servers ko jaati hain jinhe attacker dekh sakta hai." }
] }
```

## Do filter languages

**Capture filters (BPF)**, jo tcpdump aur `tshark -f` use karte hain, decide karte hain ki kya
record hoga. Ye simple aur fast hain:

```
host 203.0.113.80
net 192.168.1.0/24
tcp port 443
udp and port 53
tcp[tcpflags] & tcp-syn != 0
```

**Display filters**, jo Wireshark aur `tshark -Y` use karte hain, decide karte hain ki file mein se
kya dikhega. Inhe har protocol field pata hai:

```
ip.addr == 203.0.113.80
tcp.flags.syn == 1 && tcp.flags.ack == 0
http.request.method == "POST"
dns.qry.name contains "example"
tls.handshake.extensions_server_name
```

Dono ko mix kar dena beginners ki sabse common galti hai: `tcp port 80` BPF hai,
`tcp.port == 80` display filter hai.

```knowledge-check
{ "questions": [
  { "id": "nho-capt-filters-q1", "type": "mcq",
    "prompt": "Port 443 se aane ya jaane wale packets ke liye kaunsa valid tshark display filter (-Y) hai?",
    "options": [{"id":"a","text":"tcp port 443"},{"id":"b","text":"port 443"},{"id":"c","text":"tcp.port == 443"},{"id":"d","text":"dst port 443"}],
    "correct": "c",
    "explanation": "Display filters protocol.field syntax use karte hain. Baaki teen BPF capture-filter syntax hain." }
] }
```

## Fields nikaalna

Scripts mein tshark ki asli taakat `-T fields` hai: chune hue fields print karo, har line pe
ek packet, `sort`, `uniq` aur `awk` ke liye ready.

```bash
# kisne kisse baat ki
tshark -r capture.pcap -T fields -e ip.src -e ip.dst | sort | uniq -c

# DNS mein dekha gaya har hostname
tshark -r capture.pcap -Y dns.flags.response==0 -T fields -e dns.qry.name

# har HTTP request
tshark -r capture.pcap -Y http.request -T fields -e http.host -e http.request.uri

# har packet ka protocol stack
tshark -r capture.pcap -T fields -e frame.number -e frame.protocols

# conversation statistics
tshark -r capture.pcap -q -z conv,tcp
```

Raat ke 3 baje analyst yahi karta hai: 50,000 packets ko das line ke jawab mein badalna.

```knowledge-check
{ "questions": [
  { "id": "nho-capt-fields-q1", "type": "mcq",
    "prompt": "Tumhe capture ke har alag destination IP ki list counts ke saath chahiye. Kaunsi pipeline sahi hai?",
    "options": [{"id":"a","text":"tshark -r c.pcap -V | grep dst"},{"id":"b","text":"tshark -r c.pcap -T fields -e ip.dst | sort | uniq -c"},{"id":"c","text":"tcpdump -r c.pcap -c 1"},{"id":"d","text":"tshark -r c.pcap -z dst"}],
    "correct": "b",
    "explanation": "-T fields -e ip.dst har packet ka ek destination print karta hai; sort | uniq -c har alag value ginta hai." }
] }
```
