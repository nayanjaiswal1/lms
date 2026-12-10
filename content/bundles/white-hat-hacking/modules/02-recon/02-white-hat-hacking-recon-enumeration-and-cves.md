---
kind: lesson
stable_key: white-hat-hacking/recon/enumeration-and-cves
course: white-hat-hacking
section: recon
section_title: 'Chapter 2: Reconnaissance and Scanning'
section_position: 2
title: Enumeration, Banners and CVEs
position: 2
estimated_minutes: 20
source:
  - NVD - National Vulnerability Database
  - CVE-2011-2523 vsftpd 2.3.4 backdoor
  - Exploit-DB / searchsploit
  - FIRST CVSS v3.1 specification
---

## Enumeration: ask each service what it is

Once you know which ports are open, **enumerate** each service: version,
configuration, users, shares, anything it will tell you.

```bash
nc 10.10.0.7 22                 # SSH announces its version first
nc 10.10.0.7 21                 # FTP banner
curl -sI http://10.10.0.7/      # web server headers
printf 'INFO\r\n' | nc 10.10.0.7 6379    # Redis without auth
```

Per service, the classic questions:

| Service | Check |
|---------|-------|
| FTP 21 | anonymous login allowed? writable? version |
| SSH 22 | version, auth methods (password allowed?) |
| SMB 445 | null session, shares, signing disabled |
| HTTP 80/443 | tech stack, hidden directories, virtual hosts |
| Redis 6379, MongoDB 27017, Elasticsearch 9200 | **no authentication by default** in old versions |
| SNMP 161/udp | community string `public` leaking the whole config |

```knowledge-check
{ "questions": [
  { "id": "whh-enum-banner-q1", "type": "mcq",
    "prompt": "Why are Redis, MongoDB and Elasticsearch so often critical findings in internal pentests?",
    "options": [{"id":"a","text":"They are always out of date"},{"id":"b","text":"Older versions accept connections with no authentication, giving anyone full read/write access to the data"},{"id":"c","text":"They run as Windows services"},{"id":"d","text":"They use UDP"}],
    "correct": "b",
    "explanation": "Default no-auth plus a reachable port means anyone on the network owns the data, and with Redis often the server too." }
] }
```

## From version to vulnerability: CVEs

A **CVE** (Common Vulnerabilities and Exposures) id names one known
vulnerability, like `CVE-2021-44228` (Log4Shell). The **NVD** adds a **CVSS**
score from 0 to 10 (critical is 9.0+).

Workflow:

1. Get the exact version from the banner or `nmap -sV`.
2. Search: NVD, the vendor's advisories, Exploit-DB (`searchsploit vsftpd
   2.3.4`), GitHub.
3. Confirm the version is really affected (backported patches on Ubuntu and
   RHEL keep old version numbers while fixing bugs).
4. Prefer to verify safely over running a public exploit blindly.

Famous examples you will meet in labs and interviews:

- **vsFTPd 2.3.4 (CVE-2011-2523):** a backdoored release; a username ending
  in `:)` opened a root shell on port 6200.
- **EternalBlue (CVE-2017-0144):** SMBv1 remote code execution, used by
  WannaCry.
- **Log4Shell (CVE-2021-44228):** `${jndi:ldap://...}` in any logged string
  ran attacker code in Java apps.
- **Heartbleed (CVE-2014-0160):** OpenSSL leaked server memory, including
  private keys.

```knowledge-check
{ "questions": [
  { "id": "whh-enum-cve-q1", "type": "mcq",
    "prompt": "An Ubuntu server's banner shows an old OpenSSH version with a known CVE. Why should you not report it as vulnerable immediately?",
    "options": [{"id":"a","text":"Banners are always fake"},{"id":"b","text":"Distributions backport security fixes without changing the upstream version number, so it may already be patched"},{"id":"c","text":"CVEs do not apply to SSH"},{"id":"d","text":"Only CVSS 10 bugs are reportable"}],
    "correct": "b",
    "explanation": "Ubuntu and RHEL patch the bug and keep the version string. Check the distro's package version and security notices before claiming it." }
] }
```

## Content discovery on web servers

Web servers hide paths that are never linked: `/backup/`, `/admin/`,
`/.git/`, `/api/v1/`. Tools like **gobuster**, **ffuf** and **dirb** request
thousands of names from a wordlist and report what does not 404.

```bash
ffuf -u http://10.10.0.7/FUZZ -w /usr/share/seclists/Discovery/Web-Content/common.txt -fc 404
gobuster dir -u http://10.10.0.7/ -w common.txt -x php,bak,zip
```

At its heart it is a loop you can write yourself:

```bash
while read w; do
  code=$(curl -s -o /dev/null -w '%{http_code}' "http://10.10.0.7/$w/")
  [ "$code" != 404 ] && echo "$code /$w/"
done < wordlist.txt
```

Watch for 200, 301/302 (exists, redirects), 401/403 (exists, protected: try
other methods or paths around it).

```knowledge-check
{ "questions": [
  { "id": "whh-enum-dirs-q1", "type": "mcq",
    "prompt": "During directory brute forcing, /admin/ returns 403 Forbidden. What does that tell you?",
    "options": [{"id":"a","text":"The path does not exist"},{"id":"b","text":"The path exists but access is denied - worth probing further"},{"id":"c","text":"The server is down"},{"id":"d","text":"You are blocked from the whole site"}],
    "correct": "b",
    "explanation": "403 confirms existence. Try other HTTP methods, trailing variations, or find credentials elsewhere." }
] }
```
