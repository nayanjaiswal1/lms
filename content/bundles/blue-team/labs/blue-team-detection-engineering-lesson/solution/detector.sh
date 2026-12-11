cd ~/work && cat > fixme/detect.py <<'P'
import re

FLAG = re.compile(r"\s-(e|ec|enc|encodedcommand)\s")


def match(event):
    """Return True if this process-creation event is suspicious encoded PowerShell."""
    image = event.get("Image", "").lower()
    parent = event.get("ParentImage", "").lower()
    cmd = " " + event.get("CommandLine", "").lower() + " "
    return image.endswith("powershell.exe") and not parent.endswith("ccmexec.exe") and bool(FLAG.search(cmd))
P
