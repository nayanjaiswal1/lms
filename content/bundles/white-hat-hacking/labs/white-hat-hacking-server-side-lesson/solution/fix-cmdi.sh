cat > ~/work/fixme/ping.py <<'PY'
import subprocess


def ping(host: str) -> str:
    if host.startswith("-"):
        raise ValueError("bad host")
    out = subprocess.run(["ping", "-c", "1", "-W", "1", host], capture_output=True, text=True)
    return out.stdout + out.stderr
PY
