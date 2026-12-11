cd ~/work && cat > fixme/scan.py <<'P'
import pickletools

ALLOWED = {("collections", "OrderedDict")}
STRINGS = {"SHORT_BINUNICODE", "BINUNICODE", "UNICODE", "BINUNICODE8", "SHORT_BINSTRING", "BINSTRING", "STRING"}


def is_safe(path):
    """Return True if the pickle at path only references allowed globals. Never unpickle it."""
    recent = []
    with open(path, "rb") as f:
        try:
            for op, arg, _ in pickletools.genops(f):
                if op.name in STRINGS:
                    recent = (recent + [arg])[-2:]
                elif op.name in ("GLOBAL", "INST"):
                    if tuple(arg.split(" ", 1)) not in ALLOWED:
                        return False
                elif op.name == "STACK_GLOBAL":
                    if len(recent) < 2 or tuple(recent) not in ALLOWED:
                        return False
        except Exception:
            return False
    return True
P
