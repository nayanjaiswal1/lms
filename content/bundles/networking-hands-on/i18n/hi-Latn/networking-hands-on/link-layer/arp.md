## ARP: IP se MAC tak

Ethernet pe IP packet bhejne ke liye agle hop ka MAC chahiye. **ARP** poochta hai:

```
Who has 192.168.1.1? Tell 192.168.1.23        (broadcast request)
192.168.1.1 is at 00:1a:2b:3c:4d:5e           (unicast reply)
```

Hosts jawab cache kar lete hain (Linux pe `ip neigh`, Windows pe `arp -a`).

ARP mein **koi authentication nahi** hai. Koi bhi host reply bhej sakta hai, wo bhi jo kisi ne
maangi hi nahi (*gratuitous ARP*), aur zyaadatar systems apna cache update kar lete hain.

```knowledge-check
{"questions": [{"id": "nho-arp-basic-q1", "type": "mcq", "prompt": "Linux pe ARP (neighbour) cache kaunsi command dikhati hai?", "options": [{"id": "a", "text": "ss -tln"}, {"id": "b", "text": "arp-scan --spoof"}, {"id": "c", "text": "ip neigh"}, {"id": "d", "text": "ip route"}], "correct": "c", "explanation": "ip neigh kernel ke seekhe hue IP-to-MAC mappings dikhata hai."}]}
```

## ARP spoofing (man in the middle)

Usi LAN pe attacker baar baar victim ko bolta hai "gateway 192.168.1.1 *mere* MAC pe hai"
aur gateway ko bolta hai "victim *mere* MAC pe hai". Dono apna traffic attacker se hoke
bhejte hain, attacker use aage forward kar deta hai, aur jo bhi unencrypted hai use padh
ya badal sakta hai.

Capture mein ye kaisa dikhta hai:

- **ek IP, do MACs**: 192.168.1.1 ki replies asli router ke MAC se bhi aur
  ek doosre MAC se bhi;
- ek MAC se bina maange ARP replies ki baadh.

Wireshark ise "duplicate use of IP address detected" flag karta hai.

Defences:

- Managed switches pe **Dynamic ARP Inspection** (ARP ko DHCP snooping bindings se
  check karta hai).
- Critical gateways ke liye static ARP entries (scale nahi hota).
- Har jagah **encryption** (TLS, SSH, VPN), taaki man in the middle ko sirf ciphertext dikhe.
  Ye wo defence hai jo hamesha kaam karta hai.
- Gateway ka MAC badalne pe IDS alerts (arpwatch, Zeek).

```knowledge-check
{"questions": [{"id": "nho-arp-spoof-q1", "type": "mcq", "prompt": "Capture mein 192.168.1.1 ko 00:1a:2b:3c:4d:5e bhi claim karta hai aur 08:00:27:66:66:66 bhi, jo har second reply bhejta hai. Sabse zyaada kya ho raha hoga?", "options": [{"id": "a", "text": "08:00:27:66:66:66 gateway ko ARP-spoof kar raha hai"}, {"id": "b", "text": "Router mein do network cards hain"}, {"id": "c", "text": "DHCP toota hua hai"}, {"id": "d", "text": "Normal ARP caching"}], "correct": "a", "explanation": "Gateway IP ke liye doosre MAC se baar baar bina maange replies classic spoofing signature hai."}]}
```
