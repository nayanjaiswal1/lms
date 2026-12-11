cd /home/labuser/work && python3 -c "
import sys; sys.path.insert(0,'.')
from fixme.detect import match
PS='C:\\\\Windows\\\\System32\\\\WindowsPowerShell\\\\v1.0\\\\powershell.exe'
def e(cmd, parent='C:\\\\Windows\\\\explorer.exe', img=PS): return dict(Image=img, ParentImage=parent, CommandLine=cmd)
yes=[e('powershell -enc AAAA'), e('PowerShell.exe -NoP -EncodedCommand AAAA'), e('powershell.exe -w hidden -ec AAAA'), e('powershell -e AAAA')]
no=[e('powershell -enc AAAA', parent='C:\\\\Windows\\\\CCM\\\\CcmExec.exe'), e('powershell -File encode-report.ps1'), e('powershell -ExecutionPolicy Bypass -File x.ps1'), e('notepad.exe -enc', img='C:\\\\Windows\\\\notepad.exe')]
assert all(match(x) for x in yes), [x for x in yes if not match(x)]
assert not any(match(x) for x in no), [x for x in no if match(x)]
"
