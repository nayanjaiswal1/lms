D=/home/labuser/work/day-92
C="$D/sshd_config"
[ -f "$C" ] || { echo "sshd_config not found"; exit 1; }
cmp -s "$C" "$D/.orig/sshd_config" && { echo "sshd_config is still the original"; exit 1; }
grep -qE '^\s*HostKey' "$C" || { echo "keep the HostKey line"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
python3 - <<'PY' "$C" "$T" || exit 1
import subprocess, sys
cfg, T = sys.argv[1], sys.argv[2]
def eff(user):
    args = ["/usr/sbin/sshd", "-T", "-f", cfg] + (["-C", "user=%s,host=h.example,addr=203.0.113.9" % user] if user else [])
    r = subprocess.run(args, capture_output=True, text=True)
    if r.returncode != 0:
        print("sshd rejects the file: " + r.stderr.strip().splitlines()[0]); sys.exit(1)
    d = {}
    for l in r.stdout.splitlines():
        k, _, v = l.partition(" "); d[k] = v
    return d
want = {"permitrootlogin": ["no"], "passwordauthentication": ["no"], "permitemptypasswords": ["no"], "pubkeyauthentication": ["yes"],
        "x11forwarding": ["no"], "allowagentforwarding": ["no"]}
for user in (None, "deploy", "alice"):
    d = eff(user); who = ("for user " + user) if user else "by default"
    for k, v in want.items():
        if d.get(k) not in v:
            print("%s is %r %s, expected %s" % (k, d.get(k), who, v[0])); sys.exit(1)
d = eff(None)
if int(d["maxauthtries"]) > 3: print("maxauthtries must be 3 or less"); sys.exit(1)
if int(d["logingracetime"]) > 60: print("logingracetime must be 60 seconds or less"); sys.exit(1)
if not (0 < int(d["clientaliveinterval"]) <= 300): print("clientaliveinterval must be between 1 and 300"); sys.exit(1)
if not (0 < int(d["clientalivecountmax"]) <= 3): print("clientalivecountmax must be between 1 and 3"); sys.exit(1)
if d.get("allowusers", "") == "" and d.get("allowgroups", "") == "": print("restrict who may log in with AllowUsers or AllowGroups"); sys.exit(1)
for k in ("ciphers", "macs"):
    for bad in ("cbc", "3des", "md5", "arcfour", "-96"):
        if bad in d[k]: print("%s still allows a weak algorithm (%s)" % (k, bad)); sys.exit(1)
PY
