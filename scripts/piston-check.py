"""Prove that a Piston Pod runs code and still contains it, without a privileged container.

usage: python3 scripts/piston-check.py <namespace>     e.g. mindforge-stage-piston
Run on a cluster node (it calls the Service address). It floods memory and processes inside the jail, so use it on a
staging copy, not on the live site. Exits 1 when a check fails. Guide: docs/labs.md "Piston sandbox".
"""
import json, subprocess, sys, time, urllib.request

if len(sys.argv) != 2:
    sys.exit(__doc__)
NS = sys.argv[1]
LANGS = {
    "python": ("a.py", "print('ok')"),
    "javascript": ("a.js", "console.log('ok')"),
    "typescript": ("a.ts", "const s: string = 'ok'; console.log(s)"),
    "go": ("a.go", 'package main\nimport "fmt"\nfunc main() { fmt.Println("ok") }'),
    "java": ("Main.java", 'public class Main { public static void main(String[] a) { System.out.println("ok"); } }'),
}
failed = False


def kubectl(*args):
    return subprocess.run(["kubectl", "-n", NS, *args], capture_output=True, text=True, check=True).stdout.strip()


def pod_exec(command):
    return kubectl("exec", "deploy/piston", "-c", "piston", "--", "sh", "-c", command)


def check(name, ok, detail=""):
    global failed
    failed = failed or not ok
    print(f"{'ok  ' if ok else 'FAIL'} {name}{'' if ok else f': {detail}'}", flush=True)


BASE = f"http://{kubectl('get', 'svc', 'piston', '-o', 'jsonpath={.spec.clusterIP}')}:2000/api/v2"


def call(path, body=None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(BASE + path, data, {"content-type": "application/json"})
    with urllib.request.urlopen(req, timeout=60) as r:
        return json.load(r)


def run(language, name, code, **extra):
    out = call("/execute", {"language": language, "version": "*", "files": [{"name": name, "content": code}], **extra})
    if out.get("compile") and out["compile"]["code"] != 0:
        return out["compile"]
    return out["run"]


def python(code, **extra):
    return run("python", "a.py", code, **extra)


missing = set(LANGS)
for _ in range(90):
    try:
        missing = set(LANGS) - {r["language"] for r in call("/runtimes")}
    except OSError as e:
        print("waiting for piston:", e, flush=True)
    if not missing:
        break
    time.sleep(10)
check("all language runtimes are installed", not missing, f"missing {sorted(missing)}")

host_root = pod_exec("cat /proc/self/uid_map").split() == ["0", "0", "4294967295"]
check("root in the container is not root on the host", not host_root, "it runs in the host's user namespace")
cgroups = pod_exec("ls /sys/fs/cgroup").split()
check("the container has a cgroup tree of its own", "kubepods" not in cgroups, "it writes to the host's, outside the Pod's limits")

for language, (name, code) in LANGS.items():
    if language not in missing:
        r = run(language, name, code)
        check(f"{language} runs", r["stdout"].strip() == "ok", r)

r = python("while True: pass")
check("an endless loop is stopped", r["signal"] == "SIGKILL", r)
r = python("x = b'x' * 10**9; print('survived')")
check("a program over its memory limit is killed", (r["signal"] == "SIGKILL" or r["code"] == 137) and "survived" not in r["stdout"], r)
r = python(
    "import os, time\nn = 0\ntry:\n    while n < 1000:\n        if os.fork() == 0:\n            time.sleep(1)\n"
    "            os._exit(0)\n        n += 1\n    print('unlimited')\nexcept OSError:\n    print('capped')"
)
check("a fork bomb hits the process limit", r["stdout"].strip() == "capped", r)
r = python(
    "import socket\ntry:\n    socket.create_connection(('1.1.1.1', 443), 2)\n    print('connected')\n"
    "except OSError:\n    print('blocked')"
)
check("student code has no network", r["stdout"].strip() == "blocked", r)
r = python("import os\nprint(sorted(p for p in os.listdir('/proc') if p.isdigit() and int(p) > 50))\nprint(os.getuid())")
lines = r["stdout"].split("\n")
check("student code sees no other processes and is not root", lines[0] == "[]" and lines[1] not in ("", "0"), r)
r = python("open('/etc/x', 'w')")
check("student code cannot write outside its folder", r["code"] == 1, r)
check("code still runs after the abuse", python("print('ok')")["stdout"].strip() == "ok")
sys.exit(1 if failed else 0)
