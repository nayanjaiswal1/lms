## Enumeration: har service se poocho ki wo kya hai

Jab pata chal jaaye ki kaunse ports open hain, har service ko **enumerate** karo: version,
configuration, users, shares, jo bhi wo bata de.

```bash
nc 10.10.0.7 22                 # SSH pehle apna version announce karta hai
nc 10.10.0.7 21                 # FTP banner
curl -sI http://10.10.0.7/      # web server headers
printf 'INFO\r\n' | nc 10.10.0.7 6379    # bina auth ka Redis
```

Har service ke classic sawaal:

| Service | Check |
|---------|-------|
| FTP 21 | anonymous login allowed? writable? version |
| SSH 22 | version, auth methods (password allowed?) |
| SMB 445 | null session, shares, signing disabled |
| HTTP 80/443 | tech stack, chhupi directories, virtual hosts |
| Redis 6379, MongoDB 27017, Elasticsearch 9200 | purane versions mein **default se koi authentication nahi** |
| SNMP 161/udp | community string `public` jo poora config leak kar de |

```knowledge-check
{"questions": [{"id": "whh-enum-banner-q1", "type": "mcq", "prompt": "Internal pentests mein Redis, MongoDB aur Elasticsearch itni baar critical findings kyun hote hain?", "options": [{"id": "a", "text": "Ye hamesha out of date hote hain"}, {"id": "b", "text": "Purane versions bina authentication ke connections accept karte hain, jisse kisi ko bhi data ka poora read/write access mil jaata hai"}, {"id": "c", "text": "Ye Windows services ki tarah chalte hain"}, {"id": "d", "text": "Ye UDP use karte hain"}], "correct": "b", "explanation": "Default no-auth aur reachable port ka matlab network pe koi bhi data ka maalik hai, aur Redis ke saath aksar server ka bhi."}]}
```

## Version se vulnerability tak: CVEs

**CVE** (Common Vulnerabilities and Exposures) id ek known vulnerability ka naam hai, jaise
`CVE-2021-44228` (Log4Shell). **NVD** 0 se 10 tak ka **CVSS** score jodta hai (9.0+ critical hai).

Workflow:

1. Banner ya `nmap -sV` se exact version nikaalo.
2. Search karo: NVD, vendor advisories, Exploit-DB (`searchsploit vsftpd 2.3.4`), GitHub.
3. Confirm karo ki version sach mein affected hai (Ubuntu aur RHEL pe backported patches bugs fix
   karte hue purane version numbers rakhte hain).
4. Public exploit aankh band karke chalane ke bajaay safe tareeke se verify karna prefer karo.

Mashhoor examples jo labs aur interviews mein milenge:

- **vsFTPd 2.3.4 (CVE-2011-2523):** backdoor wali release; `:)` pe khatam hone wala username
  port 6200 pe root shell khol deta tha.
- **EternalBlue (CVE-2017-0144):** SMBv1 remote code execution, WannaCry ne use kiya.
- **Log4Shell (CVE-2021-44228):** kisi bhi logged string mein `${jndi:ldap://...}` Java apps mein
  attacker ka code chala deta tha.
- **Heartbleed (CVE-2014-0160):** OpenSSL server memory leak karta tha, private keys samet.

```knowledge-check
{"questions": [{"id": "whh-enum-cve-q1", "type": "mcq", "prompt": "Ubuntu server ka banner ek purana OpenSSH version dikhata hai jiska known CVE hai. Use turant vulnerable report kyun nahi karna chahiye?", "options": [{"id": "a", "text": "Banners hamesha fake hote hain"}, {"id": "b", "text": "Distributions upstream version number badle bina security fixes backport karte hain, to shayad pehle se patched ho"}, {"id": "c", "text": "CVEs SSH pe laagu nahi hote"}, {"id": "d", "text": "Sirf CVSS 10 bugs report hote hain"}], "correct": "b", "explanation": "Ubuntu aur RHEL bug patch karke version string wahi rakhte hain. Claim karne se pehle distro ka package version aur security notices check karo."}]}
```

## Web servers pe content discovery

Web servers aise paths chhupate hain jo kabhi link nahi hote: `/backup/`, `/admin/`, `/.git/`,
`/api/v1/`. **gobuster**, **ffuf** aur **dirb** jaise tools wordlist se hazaaron naam request
karte hain aur jo 404 nahi hota use report karte hain.

```bash
ffuf -u http://10.10.0.7/FUZZ -w /usr/share/seclists/Discovery/Web-Content/common.txt -fc 404
gobuster dir -u http://10.10.0.7/ -w common.txt -x php,bak,zip
```

Asal mein ye ek loop hai jo tum khud likh sakte ho:

```bash
while read w; do
  code=$(curl -s -o /dev/null -w '%{http_code}' "http://10.10.0.7/$w/")
  [ "$code" != 404 ] && echo "$code /$w/"
done < wordlist.txt
```

200, 301/302 (exist karta hai, redirect karta hai), 401/403 (exist karta hai, protected hai: doosre
methods ya aas-paas ke paths try karo) pe nazar rakho.

```knowledge-check
{"questions": [{"id": "whh-enum-dirs-q1", "type": "mcq", "prompt": "Directory brute forcing ke dauraan /admin/ 403 Forbidden lautata hai. Isse kya pata chalta hai?", "options": [{"id": "a", "text": "Path exist nahi karta"}, {"id": "b", "text": "Path exist karta hai par access mana hai - aur probe karne laayak"}, {"id": "c", "text": "Server down hai"}, {"id": "d", "text": "Tum poori site se block ho"}], "correct": "b", "explanation": "403 existence confirm karta hai. Doosre HTTP methods, aakhir ke variations try karo, ya kahin aur se credentials dhoondho."}]}
```
