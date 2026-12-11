## Host route kaise chunta hai

Har host aur router ki ek **routing table** hoti hai. Har packet ke liye wo **sabse lamba
matching prefix** wala route chunta hai; `default` route (0.0.0.0/0) sab kuch match karta hai
aur sabse aakhir mein use hota hai.

```bash
ip route                  # table
ip route get 10.50.7.9    # ye destination kaunsa route lega
```

Har router IP **TTL** ek ghata deta hai; 0 pe packet drop hota hai aur ICMP "time exceeded"
wapas jaata hai. `traceroute` (Windows pe `tracert`) isi ka fayda utha ke har hop ki list
banata hai. Organisations ke beech routes **BGP** se exchange hote hain; galat ya malicious
BGP announcement (**route hijack**) poore desh ka traffic mod sakta hai.

```knowledge-check
{"questions": [{"id": "nho-rt-lpm-q1", "type": "mcq", "prompt": "Host ke routes hain: 10.0.0.0/8 via A, 10.20.0.0/16 via B aur default via C. 10.20.5.5 ka traffic kahan jaayega?", "options": [{"id": "a", "text": "Teeno mein load-balance hoga"}, {"id": "b", "text": "B se - sabse lamba matching prefix"}, {"id": "c", "text": "A se - wo pehle listed hai"}, {"id": "d", "text": "C se - default"}], "correct": "b", "explanation": "/16 /8 se zyaada specific hai; default tabhi use hota hai jab kuch aur match na kare."}]}
```

## NAT aur port forwarding

Source NAT (masquerade) andar ke `192.168.1.23:51515` ko public `198.51.100.7:40001` mein
badal deta hai aur ye mapping connection table mein rakhta hai; replies wapas badal di jaati hain.
**Destination NAT / port forwarding** inbound connections ke liye ulta karta hai.

Security notes:

- NAT internal addresses chhupata hai par firewall policy **nahi** hai: ek port forward
  ya UPnP se khula port internal host ko expose kar deta hai.
- Server ke logs mein sirf public IP dikhta hai; kaunsa internal device tha ye pata karne ke liye
  router ke NAT logs aur timestamps chahiye.

```knowledge-check
{"questions": [{"id": "nho-rt-nat-q1", "type": "mcq", "prompt": "Web server ka log 198.51.100.7 se attack dikhata hai, jo ek company ka NAT address hai. Internal machine kaise dhoondhoge?", "options": [{"id": "a", "text": "198.51.100.7 pe reverse DNS"}, {"id": "b", "text": "Ye impossible hai"}, {"id": "c", "text": "198.51.100.7 ko ping karo"}, {"id": "d", "text": "Time aur source port ko company router ke NAT translation logs se match karo"}], "correct": "d", "explanation": "Kai devices public IP share karte hain; sirf NAT table hi time+port ko ek andar ke host tak map karti hai."}]}
```
