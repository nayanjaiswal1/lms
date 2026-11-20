D=/home/labuser/work/day-92
S="$D/check.sh"
[ -f "$S" ] || { echo "check.sh not found in $D"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cat > "$T/genb.py" <<'PY'
import random, sys, os
root, seed = sys.argv[1], int(sys.argv[2])
r = random.Random(seed)
os.makedirs(root, exist_ok=True)
sy = [("kernel.randomize_va_space", ["2", "2", "1", "0"]), ("net.ipv4.conf.all.rp_filter", ["1", "1", "0", "2"]), ("net.ipv4.conf.all.accept_redirects", ["0", "0", "1"]),
      ("net.ipv4.ip_forward", ["0", "0", "1"]), ("net.ipv4.tcp_syncookies", ["1", "1", "0"]), ("fs.suid_dumpable", ["0", "0", "2", "1"])]
lines = ["# generated"]
for k, vals in sy:
    if r.random() < 0.12: continue
    v = r.choice(vals); sp = r.choice(["", " "])
    lines.append("%s%s=%s%s" % (k, sp, sp, v))
    if r.random() < 0.2: lines.append("%s = %s" % (k, r.choice(vals)))      # duplicate: last wins
    if r.random() < 0.2: lines.append("#" + k + " = " + r.choice(vals))     # commented out: ignored
    if r.random() < 0.1: lines.append("; " + k + " = " + r.choice(vals))
r.shuffle(lines)
open(root + "/sysctl.conf", "w").write("\n".join(lines) + "\n")
ld = ["# login.defs"]
for k, vals in (("PASS_MAX_DAYS", ["90", "60", "99999", "180", "91"]), ("PASS_MIN_DAYS", ["1", "7", "0"]), ("PASS_WARN_AGE", ["7", "14", "5", "0"]),
                ("UMASK", ["027", "077", "022", "037", "002"]), ("ENCRYPT_METHOD", ["SHA512", "YESCRYPT", "MD5", "SHA256", "DES"])):
    if r.random() < 0.1: continue
    ld.append("%s%s%s" % (k, r.choice(["\t", "   ", " "]), r.choice(vals)))
    if r.random() < 0.15: ld.append("%s %s" % (k, r.choice(vals)))
    if r.random() < 0.15: ld.append("#%s %s" % (k, r.choice(vals)))
open(root + "/login.defs", "w").write("\n".join(ld) + "\n")
PY
cat > "$T/ref.py" <<'PY'
import os, re, sys
d = sys.argv[1]
def sysctl(p):
    v = {}
    for l in open(p):
        l = l.split("#")[0].split(";")[0].strip()
        if "=" in l:
            k, _, x = l.partition("="); v[k.strip()] = x.strip()
    return v
def defs(p):
    v = {}
    for l in open(p):
        l = l.split("#")[0].strip()
        parts = l.split(None, 1)
        if len(parts) == 2: v[parts[0]] = parts[1].strip()
    return v
s, l = sysctl(d + "/sysctl.conf"), defs(d + "/login.defs")
fail = []
for k, want in (("kernel.randomize_va_space", "2"), ("net.ipv4.conf.all.rp_filter", "1"), ("net.ipv4.conf.all.accept_redirects", "0"),
                ("net.ipv4.ip_forward", "0"), ("net.ipv4.tcp_syncookies", "1"), ("fs.suid_dumpable", "0")):
    if s.get(k) != want: fail.append(k)
def num(k):
    try: return int(l[k])
    except Exception: return None
if num("PASS_MAX_DAYS") is None or num("PASS_MAX_DAYS") > 90: fail.append("PASS_MAX_DAYS")
if num("PASS_MIN_DAYS") is None or num("PASS_MIN_DAYS") < 1: fail.append("PASS_MIN_DAYS")
if num("PASS_WARN_AGE") is None or num("PASS_WARN_AGE") < 7: fail.append("PASS_WARN_AGE")
try:
    um = int(l["UMASK"], 8); ok = (um & 0o027) == 0o027
except Exception: ok = False
if not ok: fail.append("UMASK")
if l.get("ENCRYPT_METHOD") not in ("SHA512", "YESCRYPT"): fail.append("ENCRYPT_METHOD")
for k in sorted(fail): print("FAIL " + k)
sys.exit(1 if fail else 0)
PY
for seed in 1 2 3 4 5 6 7 8; do
  python3 "$T/genb.py" "$T/h$seed" $seed
  python3 "$T/ref.py" "$T/h$seed" > "$T/want"; wrc=$?
  ( cd /tmp && timeout 5 bash "$S" "$T/h$seed" > "$T/got" 2>"$T/err" ); grc=$?
  [ $grc -gt 1 ] && grc=2
  LC_ALL=C sort "$T/got" > "$T/got.s"
  if ! cmp -s "$T/want" "$T/got.s"; then
    echo "check.sh printed a wrong report for a host it has not seen (seed $seed):"
    diff "$T/want" "$T/got.s" | head -6 | sed 's/^</  missing: /; s/^>/  extra:   /'
    exit 1
  fi
  if [ "$wrc" -ne "$grc" ]; then echo "check.sh must exit 1 when something fails and 0 when all is fine (got $grc, seed $seed)"; exit 1; fi
done
