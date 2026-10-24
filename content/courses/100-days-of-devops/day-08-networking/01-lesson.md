---
kind: lesson
id_key: 100-days/day-08/lesson
course: 100-days-of-devops
section: day-08-networking
section_title: "Day 8: Networking tools"
section_position: 9
title: "Day 8: Inspect and probe the network"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-08
    mkdir -p "$D"
    if [ ! -s "$D/port" ]; then
      p=$((20000 + RANDOM % 10000))
      echo "$p" > "$D/port"
      echo "$((p + 1))" > "$D/closedport"
      echo "tok$RANDOM$RANDOM" > "$D/.token"
    fi
    chmod +x "$D/server.sh"
  files:
  - path: day-08/server.sh
    content: |
      #!/bin/bash
      # A tiny HTTP responder built from netcat. Logs each request line.
      D=/home/labuser/work/day-08
      PORT=$(cat "$D/port")
      TOKEN=$(cat "$D/.token")
      while true; do
        printf 'HTTP/1.0 200 OK\r\nContent-Type: text/plain\r\nX-Lab: day8\r\n\r\ntoken=%s\n' "$TOKEN" \
          | nc -N -l 127.0.0.1 "$PORT" | head -1 | tr -d '\r' >> "$D/server.log"
      done
  tasks:
  - id_key: find-interface
    title: Find your default interface and address
    points: 15
    is_stateful: true
    description: |
      Use the `ip` tool to find which network interface carries this machine's **default route** and its IPv4 address. Write them on one line, separated by a space, into `/home/labuser/work/day-08/iface.txt`, for example `eth0 10.0.0.5` (the address without the `/prefix`).
    verification_script: |
      #!/bin/bash
      f=/home/labuser/work/day-08/iface.txt
      [ -s "$f" ] || exit 1
      dev=$(ip -4 route show default | awk '{for(i=1;i<NF;i++) if($i=="dev"){print $(i+1); exit}}')
      addr=$(ip -4 -o addr show dev "$dev" | awk '{print $4}' | head -1 | cut -d/ -f1)
      [ -n "$dev" ] && [ -n "$addr" ] || exit 1
      [ "$(tr -s '[:space:]' ' ' < "$f" | sed 's/^ //; s/ $//')" = "$dev $addr" ]
    hint_context: |
      Hint 1: `ip route` prints the routing table; the line that starts with `default` names the interface after `dev`.
      Hint 2: `ip -br addr` (brief) shows each interface with its addresses.
      Hint 3: combine the interface name from `ip route show default` with the address from `ip -4 -br addr show dev NAME`.
    explanation_context: 'ip is the modern replacement for ifconfig and route. `ip addr` shows addresses, `ip route` shows where packets go, `ip link` shows interface state. The default route is where traffic goes when no more specific route matches, so the interface it names is the machine`s way out.'
    solution_script: |
      dev=$(ip -4 route show default | awk '{for(i=1;i<NF;i++) if($i=="dev"){print $(i+1); exit}}')
      addr=$(ip -4 -o addr show dev "$dev" | awk '{print $4}' | head -1 | cut -d/ -f1)
      echo "$dev $addr" > /home/labuser/work/day-08/iface.txt
  - id_key: start-listener
    title: Start a listener and prove it with ss
    points: 20
    is_stateful: true
    description: |
      `server.sh` is a tiny web responder that listens on `127.0.0.1` on the port in the file `port`. Start it **in the background** and write its PID (the shell's `$!`) into `/home/labuser/work/day-08/server.pid`. Then use `ss` to see the listening socket and write the **name of the listening process** that `ss` reports into `/home/labuser/work/day-08/listener.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-08
      [ -s "$D/server.pid" ] && [ -s "$D/listener.txt" ] || exit 1
      p=$(tr -d '[:space:]' < "$D/server.pid")
      [[ "$p" =~ ^[0-9]+$ ]] || exit 1
      ps -o args= -p "$p" 2>/dev/null | grep -q 'server\.sh' || exit 1
      port=$(cat "$D/port")
      name=""
      for _ in 1 2 3 4 5 6 7 8; do
        name=$(ss -ltnp 2>/dev/null | awk -v want="127.0.0.1:$port" '$4==want' | grep -o 'users:(("[^"]*"' | sed 's/users:(("//; s/"$//' | head -1)
        [ -n "$name" ] && break
        sleep 0.5
      done
      [ -n "$name" ] || exit 1
      [ "$(tr -d '[:space:]' < "$D/listener.txt")" = "$name" ]
    hint_context: |
      Hint 1: `./server.sh &` starts it in the background; `$!` is the PID of that background job.
      Hint 2: `ss -ltnp` lists listening (-l) TCP (-t) sockets with numbers (-n) and the owning process (-p).
      Hint 3: find the line for 127.0.0.1 and your port in `ss -ltnp`; the process name is inside `users:(("NAME",pid=...))`.
    explanation_context: 'ss replaces netstat. The usual flags are -l listening, -t TCP, -u UDP, -n numeric, -p process. "What is using port 8080?" is `ss -ltnp | grep :8080`. The listener here is netcat, because server.sh is just a loop around it. The check looks at the live socket table, so the server has to be running.'
    solution_script: |
      cd /home/labuser/work/day-08
      setsid ./server.sh >/dev/null 2>&1 &
      echo $! > server.pid
      sleep 1
      port=$(cat port)
      ss -ltnp | awk -v want="127.0.0.1:$port" '$4==want' | grep -o 'users:(("[^"]*"' | sed 's/users:(("//; s/"$//' | head -1 > listener.txt
  - id_key: curl-request
    title: Make an HTTP request with curl
    points: 20
    is_stateful: true
    description: |
      With your server running, request `http://127.0.0.1:PORT/status` using `curl` (PORT is in the file `port`). Save the response **body** into `/home/labuser/work/day-08/body.txt` and only the numeric **HTTP status code** into `/home/labuser/work/day-08/code.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-08
      [ -s "$D/body.txt" ] && [ -s "$D/code.txt" ] || exit 1
      [ "$(tr -d '[:space:]' < "$D/code.txt")" = 200 ] || exit 1
      grep -qx "token=$(cat "$D/.token")" "$D/body.txt" || exit 1
      grep -q '^GET /status HTTP' "$D/server.log"
    hint_context: |
      Hint 1: `curl -s` hides the progress meter, `-o FILE` writes the body to a file.
      Hint 2: `-w '%{http_code}'` prints the status code after the transfer.
      Hint 3: `curl -s -o body.txt -w '%{http_code}' http://127.0.0.1:$(cat port)/status > code.txt`
    explanation_context: 'curl is the Swiss army knife for HTTP. -s silences progress, -o saves the body, -w formats facts about the transfer, -i or -D shows headers and -X sets the method. Status codes group by first digit: 2xx success, 3xx redirect, 4xx client error, 5xx server error. The server logged your request line, which is how the check knows curl really made the call.'
    solution_script: |
      cd /home/labuser/work/day-08
      curl -s -o body.txt -w '%{http_code}' "http://127.0.0.1:$(cat port)/status" > code.txt
      sleep 0.5
  - id_key: probe-ports
    title: Probe an open and a closed port with nc
    points: 20
    is_stateful: true
    description: |
      Use `nc` in port-check mode to test two ports on `127.0.0.1`: the server port (file `port`) and the unused port in the file `closedport`. Write two lines into `/home/labuser/work/day-08/ports.txt` in the form `PORT open` or `PORT closed`, server port first, based on what you observed.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-08
      [ -s "$D/ports.txt" ] || exit 1
      o=$(cat "$D/port"); c=$(cat "$D/closedport")
      ok=0
      for _ in 1 2 3 4 5 6; do
        nc -z -w 1 127.0.0.1 "$o" 2>/dev/null && { ok=1; break; }
        sleep 0.5
      done
      [ "$ok" = 1 ] || exit 1
      nc -z -w 1 127.0.0.1 "$c" 2>/dev/null && exit 1
      [ "$(sed 's/[[:space:]]\+/ /g; s/ $//' "$D/ports.txt")" = "$(printf '%s open\n%s closed' "$o" "$c")" ]
    hint_context: |
      Hint 1: `nc -z HOST PORT` connects and closes without sending data; its exit status tells you if it worked.
      Hint 2: `nc -z -w 1 127.0.0.1 PORT && echo open || echo closed` (the -w 1 sets a one second timeout).
      Hint 3: run that once for `$(cat port)` and once for `$(cat closedport)`, appending `PORT open|closed` lines.
    explanation_context: 'nc -z is the quickest "can I reach this port?" test: exit status 0 means a connection was accepted, non-zero means refused or timed out. "Connection refused" means the host answered but nothing listens; a timeout usually means a firewall dropped the packets. That difference is the first thing to check when a service is unreachable.'
    solution_script: |
      cd /home/labuser/work/day-08
      : > ports.txt
      for f in port closedport; do
        p=$(cat "$f")
        if nc -z -w 1 127.0.0.1 "$p"; then echo "$p open"; else echo "$p closed"; fi >> ports.txt
      done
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
