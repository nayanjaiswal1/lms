# Builds events.jsonl: Sysmon-style process creation events (EventID 1).
import json, random
r = random.Random(11)
B64 = "SQBFAFgAIAAoAE4AZQB3AC0ATwBiAGoAZQBjAHQAIABOAGUAdAAuAFcAZQBiAEMAbABpAGUAbgB0ACkA"
normal = [
    ("C:\\Windows\\explorer.exe", "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe", "chrome.exe --type=renderer"),
    ("C:\\Windows\\explorer.exe", "C:\\Windows\\System32\\notepad.exe", "notepad.exe C:\\Users\\x\\notes.txt"),
    ("C:\\Windows\\explorer.exe", "C:\\Windows\\System32\\WindowsPowerShell\\v1.0\\powershell.exe", "powershell.exe -NoProfile -File C:\\scripts\\inventory.ps1"),
    ("C:\\Windows\\System32\\services.exe", "C:\\Windows\\System32\\svchost.exe", "svchost.exe -k netsvcs"),
    ("C:\\Windows\\explorer.exe", "C:\\Program Files\\Microsoft Office\\root\\Office16\\EXCEL.EXE", "EXCEL.EXE /dde"),
    ("C:\\Windows\\explorer.exe", "C:\\Windows\\System32\\WindowsPowerShell\\v1.0\\powershell.exe", "powershell.exe Get-Process -Name explorer"),
]
ev = []
for i in range(60):
    p, img, cmd = r.choice(normal)
    ev.append(dict(host="ws-%02d" % r.randint(1, 30), user=r.choice(["ravi", "neha", "arjun", "priya"]), ParentImage=p, Image=img, CommandLine=cmd))
PS = "C:\\Windows\\System32\\WindowsPowerShell\\v1.0\\powershell.exe"
SCCM = "C:\\Windows\\CCM\\CcmExec.exe"
for h in ("ws-04", "ws-09", "ws-12"):
    ev.append(dict(host=h, user="SYSTEM", ParentImage=SCCM, Image=PS, CommandLine="powershell.exe -NoProfile -ExecutionPolicy Bypass -EncodedCommand " + B64[:40]))
ev.append(dict(host="ws-17", user="neha", ParentImage="C:\\Program Files\\Microsoft Office\\root\\Office16\\WINWORD.EXE", Image=PS, CommandLine="powershell.exe -nop -w hidden -enc " + B64))
ev.append(dict(host="ws-17", user="neha", ParentImage="C:\\Windows\\System32\\wbem\\WmiPrvSE.exe", Image=PS, CommandLine="POWERSHELL.EXE -W Hidden -EC " + B64[10:]))
ev.append(dict(host="ws-22", user="arjun", ParentImage="C:\\Windows\\explorer.exe", Image=PS, CommandLine="powershell -e " + B64[4:]))
ev.append(dict(host="ws-08", user="priya", ParentImage="C:\\Windows\\explorer.exe", Image=PS, CommandLine="powershell.exe -ExecutionPolicy Bypass -File C:\\Users\\priya\\encode-report.ps1"))
r.shuffle(ev)
with open("events.jsonl", "w") as f:
    for n, e in enumerate(ev, 1):
        f.write(json.dumps(dict(record_id=1000 + n, EventID=1, **e)) + "\n")
