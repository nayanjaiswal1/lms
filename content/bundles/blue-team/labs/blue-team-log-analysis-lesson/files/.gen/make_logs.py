# Builds logs/auth.log and logs/access.log with background noise and one intrusion.
import os, random
r = random.Random(42)
os.makedirs("logs", exist_ok=True)
ev = []  # (seconds since 00:00, line)

def ts(s):
    return "Dec  3 %02d:%02d:%02d" % (s // 3600, s // 60 % 60, s % 60)

pid = [3000]
def auth(s, msg):
    pid[0] += r.randint(1, 9)
    ev.append((s, "%s web01 sshd[%d]: %s" % (ts(s), pid[0], msg)))

for i in range(40):  # normal admin logins
    s = r.randint(0, 86000)
    auth(s, "Accepted publickey for %s from 10.0.1.%d port %d ssh2: ED25519 SHA256:k3y" % (r.choice(["ravi", "neha", "ops"]), r.randint(10, 30), r.randint(40000, 60000)))
for i in range(25):  # random internet noise
    s = r.randint(0, 86000)
    auth(s, "Invalid user %s from 45.%d.%d.%d port %d" % (r.choice(["admin", "test", "oracle", "ubuntu"]), r.randint(1, 250), r.randint(1, 250), r.randint(1, 250), r.randint(40000, 60000)))
users = ["root", "admin", "deploy", "ubuntu", "git", "postgres"]
s = 2 * 3600 + 5 * 60
for i in range(180):  # the brute force
    s += r.randint(1, 3)
    u = users[i % len(users)]
    auth(s, "Failed password for %s%s from 203.0.113.77 port %d ssh2" % ("" if u in ("root", "deploy", "ubuntu") else "invalid user ", u, r.randint(40000, 60000)))
for i in range(30):
    s2 = r.randint(1000, 80000)
    auth(s2, "Failed password for ravi from 10.0.1.12 port %d ssh2" % r.randint(40000, 60000)) if i < 2 else None
auth(s + 4, "Accepted password for deploy from 203.0.113.77 port 51022 ssh2")
auth(s + 5, "pam_unix(sshd:session): session opened for user deploy(uid=1002) by (uid=0)")
ev.append((s + 70, "%s web01 sudo:   deploy : TTY=pts/1 ; PWD=/home/deploy ; USER=root ; COMMAND=/usr/bin/cat /etc/shadow" % ts(s + 70)))
open("logs/auth.log", "w").write("\n".join(l for _, l in sorted(ev)) + "\n")

web = []
def acc(s, ip, req, code, size, ua):
    web.append((s, '%s - - [03/Dec/2026:%02d:%02d:%02d +0530] "%s HTTP/1.1" %d %d "-" "%s"' % (ip, s // 3600, s // 60 % 60, s % 60, req, code, size, ua)))
UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"
for i in range(400):
    acc(r.randint(0, 86000), "49.36.%d.%d" % (r.randint(1, 250), r.randint(1, 250)), "GET %s" % r.choice(["/", "/shoes", "/cart", "/static/app.js", "/product?id=%d" % r.randint(1, 90)]), 200, r.randint(500, 9000), UA)
s = 3 * 3600
for i in range(60):
    s += 1
    acc(s, "198.51.100.23", "GET /product?id=%d%s" % (i, r.choice(["%27%20AND%201=1--", "%20UNION%20SELECT%20NULL--", "%27%20OR%20SLEEP(5)--"])), r.choice([200, 500]), r.randint(200, 900), "sqlmap/1.8.11#stable (https://sqlmap.org)")
acc(s + 300, "198.51.100.23", "POST /admin/upload", 200, 120, UA)
for c in ["id", "whoami", "cat%20/etc/passwd", "uname%20-a"]:  # ggignore: fake attack-log payload, not a secret
    s += 20
    acc(s + 300, "198.51.100.23", "GET /uploads/img.php?cmd=%s" % c, 200, r.randint(30, 900), UA)
open("logs/access.log", "w").write("\n".join(l for _, l in sorted(web)) + "\n")
