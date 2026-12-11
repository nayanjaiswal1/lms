cd /home/labuser/work/fixme && python3 - <<'PY'
import os, tempfile
from files import safe_path
b = tempfile.mkdtemp(); os.makedirs(os.path.join(b, "sub")); open(os.path.join(b, "a.txt"), "w").close()
assert os.path.realpath(safe_path(b, "a.txt")) == os.path.realpath(os.path.join(b, "a.txt"))
assert os.path.realpath(safe_path(b, "sub/../a.txt")) == os.path.realpath(os.path.join(b, "a.txt"))
for bad in ["../etc/passwd", "/etc/passwd", "sub/../../x", "../" + os.path.basename(b) + "x/f"]:
    try:
        safe_path(b, bad); raise SystemExit("allowed " + bad)
    except ValueError:
        pass
PY
