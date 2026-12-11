cd ~/work && cat > fixme/redact.py <<'P'
import re

EMAIL = re.compile(r"[\w.+-]+@[\w-]+(?:\.[\w-]+)+")
CARD = re.compile(r"\b(?:\d[ -]?){12,15}\d\b")


def redact(line):
    """Replace email addresses with [EMAIL] and card numbers with [CARD]."""
    return CARD.sub("[CARD]", EMAIL.sub("[EMAIL]", line))
P
