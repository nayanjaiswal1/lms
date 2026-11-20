---
kind: lesson
stable_key: linux/talking-to-the-world/lesson
course: linux
section: talking-to-the-world
section_title: 'Chapter 8: Talking to the World - Networking'
section_position: 8
title: 'Lab: Prove Atlas Is Listening'
position: 7
estimated_minutes: 25
source:
  - ip(8), ss(8), ping(8), dig(1), curl(1), ssh(1), ssh_config(5), ssh-keygen(1), ufw(8) manual pages
  - hosts(5), resolv.conf(5) manual pages
---

## Why this matters

The payment provider says they cannot reach atlas. Before blaming them, you
prove what is listening, what it answers, and how you would reach it over SSH.
Each task is checked automatically.

## Before you start

```bash
ls ~/work/site
ss -tln
```

What this does: shows the two files you will serve, and confirms nothing listens
on 8080 yet.

## Task 1: open the shop's front door

Serve `~/work/site` over HTTP on port 8080 with Python's built-in web server,
in the background so you keep your prompt.

[[lab-task:1]]

Check yourself: `ss -tln | grep 8080` shows a listener.

## Task 2: read the response headers

Save only the HTTP response headers of `http://localhost:8080/` into
`~/work/answers/headers.txt`.

[[lab-task:2]]

What you should see:

```
$ curl -I http://localhost:8080/
HTTP/1.0 200 OK
Server: SimpleHTTP/0.6 Python/3.12.3
Content-type: text/html
...
```

## Task 3: ask the API a question

Fetch `http://localhost:8080/status.json` with curl and extract only the
`version` field with jq. Save that value (no quotes) into
`answers/api-version.txt`.

[[lab-task:3]]

## Task 4: a shortcut for SSH

Create `~/.ssh/config` with a host entry `atlas` for address `10.0.0.42`, user
`deploy`, port `2222`, key `~/.ssh/atlas_ed25519`. `~/.ssh` must be 700 and
the config 600.

[[lab-task:4]]

## Task 5: which doors are open?

Test which of the ports 8080, 8081 and 9090 on `127.0.0.1` accept a TCP
connection, and save the open ones, one per line, into
`answers/open-ports.txt`. `nc` is not installed; lesson 7 showed the bash
`/dev/tcp` trick.

[[lab-task:5]]

## Remember

- A server is a process listening on a port; `ss -tln` proves it.
- `curl -I` headers, `curl -s | jq -r .field` JSON.
- `~/.ssh/config` with 700/600 permissions.
- `bash -c '</dev/tcp/HOST/PORT'` tests a port anywhere.

> **End of day 8.** `ss -tulpn` showed brewbot listening on 127.0.0.1 only, and
> nginx's config had the wrong upstream port. One fix and the payment provider
> is happy. Rhea: "You're doing a lot of things by hand. Tomorrow, teach atlas
> to do them itself." Tom's note: "Lazy admins write scripts."
