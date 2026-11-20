"""Self-test bundle labs against a real lab image.

For each lab folder of a course bundle (content/bundles/<course>/labs/<key>/, holding lab.yaml,
setup.sh, files/, grader/ and solution/) this starts a fresh container, writes `files:`, runs `setup_script` as root, then
for every task asserts that `verification_script` FAILS before `solution_script`
runs (catches always-true checks) and PASSES after it.

usage: python scripts/test-k8s-labs.py content/bundles/<course>/labs/<key> [...]
env:   LAB_IMAGE (default mindforge/lab-k8s:1.31) — build it first from lab-images/.
       LAB_READY_CMD (default "test -f /tmp/lab-ready") — in-container readiness probe, e.g.
       "test -d /home/labuser/work" for images without a lab-ready marker (git course on lab-debug).
       LAB_SETUP_USER (default root) - user that runs setup_script; labuser matches the backend.
       LAB_IDEMPOTENT=1 - after the solution passes, re-run setup_script and the solution and require verify to still pass.
       LAB_RUN_ARGS - extra `docker run` args, e.g. "--runtime sysbox-runc" for the nested-docker image.
       LAB_CHEATS=file.json - {"<task id_key>": "<shell shortcut>"}; run before the solution, verify must still FAIL.
Works for any lab image, not just k8s.
"""
import json, os, re, subprocess, sys, time, uuid

import yaml

IMAGE = os.environ.get("LAB_IMAGE", "mindforge/lab-k8s:1.31")
READY_CMD = os.environ.get("LAB_READY_CMD", "test -f /tmp/lab-ready")
# The backend runs setup_script as the image's default USER (container.go ExecSetup passes no --user),
# which is labuser for every lab image; set LAB_SETUP_USER=labuser to reproduce that exactly.
SETUP_USER = os.environ.get("LAB_SETUP_USER", "root")
IDEMPOTENT = os.environ.get("LAB_IDEMPOTENT") == "1"
RUN_ARGS = os.environ.get("LAB_RUN_ARGS", "").split()
CHEATS = json.load(open(os.environ["LAB_CHEATS"])) if os.environ.get("LAB_CHEATS") else {}


def sh(name, script, user="labuser", limit=120):
    # bash -c with the script as an argument (like the backend's `timeout 10 bash -c`), so commands
    # that read stdin cannot swallow the rest of the script.
    r = subprocess.run(["docker", "exec", "-u", user, "-w", "/home/labuser/work", name, "timeout", str(limit), "bash", "-c", script],
                       capture_output=True, timeout=limit + 60)
    return r.returncode, (r.stdout + r.stderr).decode(errors="replace")


def lab_of(path):
    """Load a bundle lab folder (or its lab.yaml) into the shape run() drives."""
    d = os.path.dirname(path) if os.path.basename(path) == "lab.yaml" else path.rstrip("/")

    def read(rel):
        p = os.path.join(d, rel)
        return open(p, encoding="utf-8").read() if os.path.exists(p) else ""

    lab = yaml.safe_load(read("lab.yaml"))
    lab["setup_script"] = read("setup.sh")
    for f in lab.get("files") or []:
        f["content"] = read("files/" + f["path"])
    for t in lab["tasks"]:
        stem = re.sub(r"[^A-Za-z0-9._-]", "-", t["stable_key"])  # the bundle layout's file stem (bundle.stem)
        t["id_key"] = t["stable_key"]
        t["verification_script"] = read(f"grader/{stem}.sh")
        t["solution_script"] = read(f"solution/{stem}.sh")
    return lab.get("title") or os.path.basename(d), lab


def run(path):
    title, lab = lab_of(path)
    name = "labtest-" + uuid.uuid4().hex[:8]
    subprocess.run(["docker", "run", "-d", "--name", name, "--cap-drop", "ALL", *RUN_ARGS, IMAGE], check=True, capture_output=True)
    ok = True
    try:
        for _ in range(150):
            if subprocess.run(["docker", "exec", name, "sh", "-c", READY_CMD]).returncode == 0:
                break
            time.sleep(2)
        for f in lab.get("files") or []:
            p = "/home/labuser/work/" + f["path"]
            sh(name, f"mkdir -p \"$(dirname {p})\"; cat > {p} <<'__EOF__'\n{f['content']}\n__EOF__\n")
        rc, out = sh(name, lab.get("setup_script") or "true", user=SETUP_USER)
        if rc:
            print(f"  SETUP FAILED: {out}")
            return False
        for t in lab["tasks"]:
            # verify_timeout_seconds mirrors the backend's per-task cap (labs.TaskSnapshot.VerifyTimeout).
            lim = min(int(t.get("verify_timeout_seconds") or 120), 120)
            ver_sh = lambda: sh(name, t["verification_script"], limit=lim)
            pre, _ = ver_sh()
            cheat = CHEATS.get(t["id_key"])
            if cheat:
                crc, cout = sh(name, cheat)
                if crc:
                    ok = False
                    print(f"  [CHEAT-ERROR] {t['id_key']} exited {crc}: {cout.strip()[:300]}")
                vrc, vmsg = ver_sh()
                if vrc == 0:
                    ok = False
                    print(f"  [CHEAT-PASSES] {t['id_key']}")
                else:
                    print(f"  cheat blocked ({t['id_key']}): {vmsg.strip().splitlines()[-1][:160] if vmsg.strip() else '(no message)'}")
            rc, out = sh(name, t["solution_script"])
            ver, vout = 1, ""
            for _ in range(20):  # controllers need a moment to reconcile
                ver, vout = ver_sh()
                if ver == 0:
                    break
                time.sleep(3)
            if ver == 0 and IDEMPOTENT:
                sh(name, lab.get("setup_script") or "true", user=SETUP_USER)
                sh(name, t["solution_script"])
                ver, vout = ver_sh()
            status = "PASS" if ver == 0 and pre != 0 else ("ALWAYS-TRUE" if pre == 0 else "FAIL")
            if status != "PASS":
                ok = False
                print(f"  [{status}] {t['id_key']}\n    solution rc={rc}: {out.strip()[:600]}\n    verify: {vout.strip()[:400]}")
            else:
                print(f"  [PASS] {t['id_key']}")
    finally:
        subprocess.run(["docker", "rm", "-f", name], capture_output=True)
    return ok


if __name__ == "__main__":
    results = {}
    for p in sys.argv[1:]:
        print(p)
        results[p] = run(p)
    bad = [p for p, ok in results.items() if not ok]
    print("\nALL PASS" if not bad else "\nFAILED:\n" + "\n".join(bad))
    sys.exit(1 if bad else 0)
