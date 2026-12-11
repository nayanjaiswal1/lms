# Writes security-events.jsonl (Windows Security log export) and svc-accounts.csv for the AD lab.
import json, random
random.seed(7)
ev = []
t = 1765350000
def add(**k):
    global t
    t += random.randint(1, 20)
    k.setdefault("Computer", "DC01.shopx.local")
    ev.append({"TimeCreated": t, **k})
users = ["ravi", "priya", "anita", "neha", "arjun", "meera", "kabir", "sana", "vikram", "isha"]
for _ in range(40):
    u = random.choice(users)
    add(EventID=4624, TargetUserName=u, IpAddress="10.20.%d.%d" % (random.randint(1, 2), random.randint(10, 200)), LogonType=3)
    add(EventID=4769, TargetUserName=u + "@SHOPX.LOCAL", ServiceName="cifs/FS01", TicketEncryptionType="0x12", IpAddress="10.20.1.%d" % random.randint(10, 200))
# password spray from one host: one password, many users, failures
for u in users + ["admin", "backup", "svc_sql", "helpdesk", "hr", "finance"]:
    add(EventID=4625, TargetUserName=u, IpAddress="10.20.3.66", LogonType=3, Status="0xc000006a")
add(EventID=4624, TargetUserName="helpdesk", IpAddress="10.20.3.66", LogonType=3)
# kerberoasting: many RC4 service tickets for SPN accounts from one workstation
for s in ["svc_sql", "svc_backup", "svc_web", "svc_reporting", "svc_crm"]:
    add(EventID=4769, TargetUserName="helpdesk@SHOPX.LOCAL", ServiceName=s, TicketEncryptionType="0x17", IpAddress="10.20.3.66")
ev.sort(key=lambda e: e["TimeCreated"])
with open("security-events.jsonl", "w") as f:
    for e in ev:
        f.write(json.dumps(e) + "\n")
with open("svc-accounts.csv", "w") as f:
    f.write("account,spn,password_last_set_days,aes_enabled,admin_member\n")
    f.write("svc_sql,MSSQLSvc/db01.shopx.local:1433,1460,false,true\n")
    f.write("svc_backup,backup/bk01.shopx.local,30,true,false\n")
    f.write("svc_web,HTTP/intranet.shopx.local,200,true,false\n")
    f.write("svc_reporting,HTTP/reports.shopx.local,900,false,false\n")
    f.write("svc_crm,HTTP/crm.shopx.local,45,true,false\n")
