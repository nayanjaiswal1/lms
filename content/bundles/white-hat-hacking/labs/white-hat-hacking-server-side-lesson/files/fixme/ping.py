import subprocess


def ping(host: str) -> str:
    """Ping `host` once and return the output."""
    out = subprocess.run("ping -c 1 -W 1 " + host, shell=True, capture_output=True, text=True)
    return out.stdout + out.stderr
