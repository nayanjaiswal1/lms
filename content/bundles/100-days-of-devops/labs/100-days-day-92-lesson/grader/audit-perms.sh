D=/home/labuser/work/day-92
S="$D/audit-perms.sh"
[ -f "$S" ] || { echo "audit-perms.sh not found in $D"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cat > "$T/gen.py" <<'PY'
import os, random, sys
root, seed = sys.argv[1], int(sys.argv[2])
r = random.Random(seed)
names = ["app", "conf", "bin", "data", "logs", "ssl", "cache", "my docs", "run", "tmp"]
files = ["a.conf", "b.sh", "key.pem", "notes txt", "x.log", "run.sh", "id_rsa", "db.ini", "report v2.txt", "token"]
modes = [0o644, 0o640, 0o600, 0o755, 0o666, 0o646, 0o777, 0o4755, 0o4711, 0o4777, 0o2755, 0o664, 0o660]
dmodes = [0o755, 0o750, 0o777, 0o1777, 0o775, 0o757, 0o700, 0o2775]
os.makedirs(root, exist_ok=True)
dirs = [root]
for _ in range(r.randint(4, 7)):
    p = os.path.join(r.choice(dirs), r.choice(names) + str(r.randint(0, 9)))
    os.makedirs(p, exist_ok=True); dirs.append(p)
for d in dirs:
    for _ in range(r.randint(2, 5)):
        p = os.path.join(d, r.choice(files) + str(r.randint(0, 99)))
        open(p, "w").write("x")
        os.chmod(p, r.choice(modes))
    if r.random() < 0.4:
        os.symlink("/etc/hostname", os.path.join(d, "link%d" % r.randint(0, 9))) if not os.path.lexists(os.path.join(d, "link0")) else None
for d in dirs[1:]:
    os.chmod(d, r.choice(dmodes))
os.chmod(root, 0o755)
PY
cat > "$T/ref.py" <<'PY'
import os, stat, sys
root = sys.argv[1]
out = []
for dp, dn, fn in os.walk(root):
    for n in fn:
        p = os.path.join(dp, n); st = os.lstat(p)
        if not stat.S_ISREG(st.st_mode): continue
        rel = os.path.relpath(p, root)
        if st.st_mode & 0o002: out.append("WORLD-WRITABLE " + rel)
        if st.st_mode & 0o4000: out.append("SETUID " + rel)
    for n in dn:
        p = os.path.join(dp, n); st = os.lstat(p)
        if stat.S_ISDIR(st.st_mode) and st.st_mode & 0o002 and not st.st_mode & 0o1000:
            out.append("WORLD-WRITABLE-DIR " + os.path.relpath(p, root))
for l in sorted(out): print(l)
PY
for seed in 11 12 13; do
  python3 "$T/gen.py" "$T/t$seed" $seed
  python3 "$T/ref.py" "$T/t$seed" > "$T/want"
  ( cd /tmp && timeout 5 bash "$S" "$T/t$seed" > "$T/got" 2>"$T/err" ) || true
  LC_ALL=C sort "$T/got" > "$T/got.s"
  if ! cmp -s "$T/want" "$T/got.s"; then
    echo "audit-perms.sh gave a wrong report for a directory it has not seen (seed $seed):"
    diff "$T/want" "$T/got.s" | head -6 | sed 's/^</  missing: /; s/^>/  extra:   /'
    exit 1
  fi
done
