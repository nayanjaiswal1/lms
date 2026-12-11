cd ~/work && cat > fixme/policy.py <<'P'
import os

INBOX = "/home/labuser/work/inbox/"


def allow_tool_call(name, args):
    """Decide whether the agent may run a tool call. args is a list of strings."""
    if name == "send_email":
        return bool(args) and args[0].strip().lower().endswith("@shopx.test")
    if name == "read_file":
        return bool(args) and os.path.realpath(args[0]).startswith(INBOX)
    return False
P
