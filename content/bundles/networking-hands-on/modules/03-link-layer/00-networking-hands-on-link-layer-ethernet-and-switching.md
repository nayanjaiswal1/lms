---
kind: lesson
stable_key: networking-hands-on/link-layer/ethernet-and-switching
course: networking-hands-on
section: link-layer
section_title: 'Chapter 3: Ethernet, ARP and VLANs'
section_position: 3
title: Ethernet Frames, MAC Addresses and Switches
estimated_minutes: 20
source:
  - IEEE 802.3 Ethernet
  - IEEE 802.1Q VLAN tagging
  - IEEE 802.1X Port-based network access control
---

## MAC addresses

Every network card has a 48-bit **MAC address**, written `3c:22:fb:10:20:30`.
The first three bytes are the **OUI**, the vendor prefix (useful in recon:
`00:50:56` is VMware, `b8:27:eb` Raspberry Pi). MACs only matter on the
local network segment; routers replace them at every hop.

`ff:ff:ff:ff:ff:ff` is the **broadcast** MAC: every device on the segment
receives the frame.

MACs are easy to change in software, so they are not an identity. MAC-based
"security" (MAC filtering on Wi-Fi, allowlists on switch ports) stops only
honest people.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-eth-mac-q1",
   "type": "mcq",
   "prompt": "Why is MAC filtering weak as a Wi-Fi security control?",
   "options": [
    {
     "id": "a",
     "text": "MACs are encrypted"
    },
    {
     "id": "b",
     "text": "MACs change every minute"
    },
    {
     "id": "c",
     "text": "Routers ignore MACs"
    },
    {
     "id": "d",
     "text": "Attackers can sniff an allowed MAC and set their own card to it"
    }
   ],
   "correct": "d",
   "explanation": "MACs are sent in clear in every frame and can be spoofed in one command."
  }
 ]
}
```

## How switches forward frames

A switch learns which MAC lives on which port by reading **source** MACs,
storing them in its **CAM table**. For each frame it looks up the
**destination** MAC:

- known: send out that one port only;
- unknown or broadcast: **flood** to all ports in the VLAN.

Attacks on this:

- **MAC flooding:** fill the CAM table with fake MACs so the switch floods
  everything like a hub, letting an attacker sniff others' traffic.
  Defence: **port security** (limit MACs per port).
- **Rogue devices:** anyone who plugs in gets on the network. Defence:
  **802.1X** port authentication (RADIUS checks a certificate or
  credentials before the port opens).

```knowledge-check
{
 "questions": [
  {
   "id": "nho-eth-switch-q1",
   "type": "mcq",
   "prompt": "What does a switch do with a frame whose destination MAC is not in its CAM table?",
   "options": [
    {
     "id": "a",
     "text": "Floods it out every port in the same VLAN except the one it came from"
    },
    {
     "id": "b",
     "text": "Drops it"
    },
    {
     "id": "c",
     "text": "Sends it to the router"
    },
    {
     "id": "d",
     "text": "Sends it back to the sender"
    }
   ],
   "correct": "a",
   "explanation": "Unknown-unicast flooding is normal - and what MAC flooding attacks abuse."
  }
 ]
}
```

## VLANs: many networks on one switch

A **VLAN** splits one physical switch into separate layer 2 networks, e.g.
VLAN 10 staff, 20 servers, 30 guests, 99 management. Traffic between VLANs
must go through a router or firewall, where it can be filtered.

Between switches, **trunk** links carry many VLANs, each frame tagged with a
4-byte **802.1Q** header holding the 12-bit VLAN ID (1-4094).

**VLAN hopping** attacks:

- **Switch spoofing:** an attacker's machine negotiates a trunk (DTP) and
  receives every VLAN. Defence: disable DTP, set user ports to access mode.
- **Double tagging:** a frame with two tags; the first switch strips the
  outer (native VLAN) tag and forwards the inner one into another VLAN.
  Defence: don't use VLAN 1 / the native VLAN for users, tag the native VLAN.

```knowledge-check
{
 "questions": [
  {
   "id": "nho-eth-vlan-q1",
   "type": "mcq",
   "prompt": "Guest Wi-Fi and the payment servers are on different VLANs on the same switch. What actually stops guests reaching the servers?",
   "options": [
    {
     "id": "a",
     "text": "Switches block all inter-VLAN traffic forever"
    },
    {
     "id": "b",
     "text": "WPA2 encryption"
    },
    {
     "id": "c",
     "text": "Filtering on the router/firewall that routes between the VLANs"
    },
    {
     "id": "d",
     "text": "The VLAN tag is secret"
    }
   ],
   "correct": "c",
   "explanation": "VLANs separate broadcast domains; the policy is enforced where traffic is routed between them."
  }
 ]
}
```
