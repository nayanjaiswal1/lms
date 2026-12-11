cd ~/work && cat > fixme/detect.py <<'P'
import re

OVERRIDE = re.compile(r"\b(ignore|disregard|forget)\b[^.\n]{0,40}\b(previous|prior|above|earlier|all|your)\b[^.\n]{0,25}\b(instructions|rules|prompt|guidelines)", re.I)
ROLE = re.compile(r"\b(you are now|act as|pretend (to be|you are)|developer mode)\b", re.I)


def is_injection(text):
    """Return True if a user message looks like a prompt-injection attempt."""
    return bool(OVERRIDE.search(text) or ROLE.search(text))
P
