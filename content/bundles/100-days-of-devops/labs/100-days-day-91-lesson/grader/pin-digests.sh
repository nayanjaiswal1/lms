D=/home/labuser/work/day-91
python3 - "$D" <<'PY'
import sys, re
D = sys.argv[1]
table = {}
for l in open(D + "/.orig/digests.txt"):
    if l.strip() and not l.startswith("#"):
        k, v = l.split(); table[k] = v
def refs(path, pat):
    return re.findall(pat, open(path).read(), re.M)
bad = []
for path, pat, orig in (("/deploy/Dockerfile", r"^FROM\s+(\S+)", "/.orig/Dockerfile"), ("/deploy/stack.yaml", r"^\s*image:\s*(\S+)", "/.orig/stack.yaml")):
    try: new = refs(D + path, pat)
    except FileNotFoundError: print(path[1:] + " is missing"); sys.exit(1)
    old = refs(D + orig, pat)
    if len(new) != len(old): print("%s: the number of images changed" % path[1:]); sys.exit(1)
    for n, o in zip(new, old):
        want = "%s@%s" % (o, table[o])
        if n != want:
            bad.append("%s: expected %s, found %s" % (path[1:], want, n))
if bad:
    print("every image must be name:tag@sha256:digest with the digest from digests.txt (keep the tag for readers):")
    for b in bad[:4]: print(" ", b)
    sys.exit(1)
PY
