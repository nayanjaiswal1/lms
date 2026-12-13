---
kind: lesson
stable_key: 100-days/day-08/lesson
course: 100-days-of-devops
section: day-08-networking
section_title: 'Day 8: Networking tools'
section_position: 9
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Day 8: Inspect and probe the network'
estimated_minutes: 50
source:
  - original
---

When something does not work in production the first question is almost always the network: does the machine have an address, is the service listening, can I reach it, does the name resolve? Five small tools answer those questions. None of them need internet, and today every target is on this machine's own loopback address.

## Addresses and routes: `ip`

`ip` replaced `ifconfig` and `route`. It has an object and a verb: `ip addr`, `ip route`, `ip link`.

```bash
ip -br addr             # one line per interface: name, state, addresses
ip -4 addr show dev eth0
ip route                # where packets go; "default via GW dev IF" is the way out
ip route get 8.8.8.8    # which route and source address would be used
ip link                 # interface state and MAC address
```

The loopback interface `lo` (`127.0.0.1`) never leaves the host: it is how a service talks to something on the same machine. Every other interface has an address in a **subnet** written as `10.0.0.5/24`, meaning the first 24 bits are the network. A packet whose destination is not in any subnet follows the **default route** to a gateway.

[[lab-task:1]]

## Who is listening: `ss`

`ss` shows sockets. A **listening** socket is a server waiting for connections; an **established** one is a live conversation.

```bash
ss -ltn            # listening TCP sockets, numeric ports
ss -ltnp           # plus the process that owns each one (your own processes unless root)
ss -tn state established
ss -ltnp | grep :8080     # what is using port 8080?
```

Read the **local address** column: `127.0.0.1:8080` accepts only connections from the same machine, `0.0.0.0:8080` or `*:8080` accepts them from any interface. A service that "works locally but nobody else can reach it" is very often bound to loopback only.

[[lab-task:2]]

## Talking HTTP: `curl`

`curl` speaks HTTP (and many other protocols) from the command line, which makes it the standard way to test an API or health check.

```bash
curl -s http://127.0.0.1:8080/health          # body only
curl -i URL                                   # include response headers
curl -s -o out.json -w '%{http_code}\n' URL   # save body, print the status code
curl -X POST -H 'Content-Type: application/json' -d '{"a":1}' URL
curl -fsS URL                                 # fail on 4xx/5xx, still show errors
```

Use `-f` in scripts so an error response gives a non-zero exit status instead of silently succeeding.

[[lab-task:3]]

## Is the port open: `nc`, and what is that name: `dig`

`nc` (netcat) opens raw TCP/UDP connections. With `-z` it only checks whether a port accepts connections; with `-l` it listens, which is how today's server works.

```bash
nc -z -w 1 host 22 && echo open || echo closed
nc -l 127.0.0.1 9000        # listen once; type here, text arrives at the other side
echo hello | nc 127.0.0.1 9000
```

Two failure modes look alike but mean different things. **Connection refused** comes back immediately: the machine is reachable and nothing is listening on that port. A **timeout** means the packets never got an answer, which usually points to a firewall, a wrong address or a down host.

`dig` asks DNS for records and shows exactly which server answered:

```bash
dig +short example.com            # the A record only
dig example.com MX                # mail servers
dig @1.1.1.1 example.com          # ask a specific resolver
dig -x 192.0.2.10                 # reverse lookup
getent hosts name                 # what the system resolver (and /etc/hosts) would answer
```

There is no internet in this lab, so run `dig` only against names you can resolve locally. `dig` ignores `/etc/hosts`, while programs normally use it, so a name that works for `ping` can fail for `dig` and the other way round.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d08-q1", "type": "mcq",
    "prompt": "A service listens on 127.0.0.1:8080 inside a VM, and other machines get 'connection refused' when they try its port 8080. What is the most likely cause?",
    "options": [
      {"id": "a", "text": "It is bound to loopback only; bind to 0.0.0.0 or the machine address to accept outside connections"},
      {"id": "b", "text": "DNS is not working"},
      {"id": "c", "text": "curl is out of date"},
      {"id": "d", "text": "The default route is missing"}
    ],
    "correct": "a",
    "explanation": "Loopback addresses are only reachable from the same host. A refused connection means the host answered but nothing accepts on that address and port." },
  { "id": "d08-q2", "type": "mcq",
    "prompt": "A connection attempt to a remote port hangs for 30 seconds and then times out. What does that suggest compared with 'connection refused'?",
    "options": [
      {"id": "a", "text": "A firewall or routing problem is dropping the packets"},
      {"id": "b", "text": "The service is running fine but slow"},
      {"id": "c", "text": "The port is closed on a reachable host"},
      {"id": "d", "text": "The DNS record has expired"}
    ],
    "correct": "a",
    "explanation": "A closed port on a reachable host answers at once with a refusal. Silence means the packets were dropped or never arrived." }
] }
```
