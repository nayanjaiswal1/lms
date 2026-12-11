## MAC addresses

Har network card ka 48-bit **MAC address** hota hai, jaise `3c:22:fb:10:20:30`.
Pehle teen bytes **OUI** hain, yaani vendor prefix (recon mein kaam aata hai:
`00:50:56` VMware hai, `b8:27:eb` Raspberry Pi). MAC sirf local network segment pe
maayne rakhte hain; routers har hop pe inhe badal dete hain.

`ff:ff:ff:ff:ff:ff` **broadcast** MAC hai: segment ka har device wo frame receive karta hai.

MAC software mein aasani se badle ja sakte hain, isliye ye pehchaan nahi hain. MAC-based
"security" (Wi-Fi pe MAC filtering, switch ports pe allowlists) sirf imaandaar logon ko rokti hai.

```knowledge-check
{"questions": [{"id": "nho-eth-mac-q1", "type": "mcq", "prompt": "Wi-Fi security control ke roop mein MAC filtering kamzor kyun hai?", "options": [{"id": "a", "text": "MAC encrypted hote hain"}, {"id": "b", "text": "MAC har minute badalte hain"}, {"id": "c", "text": "Routers MAC ignore karte hain"}, {"id": "d", "text": "Attacker ek allowed MAC sniff karke apne card pe wahi set kar sakta hai"}], "correct": "d", "explanation": "MAC har frame mein clear mein jaate hain aur ek command se spoof ho jaate hain."}]}
```

## Switch frames kaise forward karta hai

Switch **source** MAC padh ke seekhta hai ki kaunsa MAC kis port pe hai, aur use apni
**CAM table** mein rakhta hai. Har frame ke liye wo **destination** MAC dhoondhta hai:

- pata hai: sirf us ek port se bhejo;
- pata nahi ya broadcast: VLAN ke saare ports pe **flood** karo.

Ispe attacks:

- **MAC flooding:** CAM table ko fake MACs se bhar do taaki switch hub ki tarah
  sab kuch flood kare, aur attacker doosron ka traffic sniff kar le.
  Defence: **port security** (har port pe MAC ki limit).
- **Rogue devices:** jo bhi plug in kare, network pe aa jaata hai. Defence:
  **802.1X** port authentication (port khulne se pehle RADIUS certificate ya
  credentials check karta hai).

```knowledge-check
{"questions": [{"id": "nho-eth-switch-q1", "type": "mcq", "prompt": "Jis frame ka destination MAC CAM table mein nahi hai, uske saath switch kya karta hai?", "options": [{"id": "a", "text": "Usi VLAN ke har port pe flood karta hai, jahan se aaya us port ko chhod ke"}, {"id": "b", "text": "Drop kar deta hai"}, {"id": "c", "text": "Router ko bhej deta hai"}, {"id": "d", "text": "Sender ko wapas bhej deta hai"}], "correct": "a", "explanation": "Unknown-unicast flooding normal hai - aur MAC flooding attacks isi ka fayda uthate hain."}]}
```

## VLANs: ek switch pe kai networks

**VLAN** ek physical switch ko alag-alag layer 2 networks mein baant deta hai, jaise
VLAN 10 staff, 20 servers, 30 guests, 99 management. VLANs ke beech ka traffic
router ya firewall se hoke jaana chahiye, jahan use filter kiya ja sakta hai.

Switches ke beech **trunk** links kai VLANs le jaate hain, har frame pe 4-byte
**802.1Q** header ka tag hota hai jisme 12-bit VLAN ID (1-4094) hoti hai.

**VLAN hopping** attacks:

- **Switch spoofing:** attacker ki machine trunk negotiate kar leti hai (DTP) aur
  har VLAN receive karti hai. Defence: DTP band karo, user ports ko access mode pe rakho.
- **Double tagging:** do tags wala frame; pehla switch bahar wala (native VLAN) tag
  hata deta hai aur andar wala doosre VLAN mein forward kar deta hai.
  Defence: users ke liye VLAN 1 / native VLAN mat use karo, native VLAN ko tag karo.

```knowledge-check
{"questions": [{"id": "nho-eth-vlan-q1", "type": "mcq", "prompt": "Guest Wi-Fi aur payment servers ek hi switch pe alag VLANs mein hain. Guests ko servers tak pahunchne se asal mein kya rokta hai?", "options": [{"id": "a", "text": "Switches saara inter-VLAN traffic hamesha block karte hain"}, {"id": "b", "text": "WPA2 encryption"}, {"id": "c", "text": "VLANs ke beech route karne wale router/firewall pe filtering"}, {"id": "d", "text": "VLAN tag secret hai"}], "correct": "c", "explanation": "VLANs broadcast domains alag karte hain; policy wahan enforce hoti hai jahan unke beech traffic route hota hai."}]}
```
