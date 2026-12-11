## Internal pentests aksar kya dhoondhte hain

Internal AD assessments baar baar wahi kuch kamzoriyaan dhoondhte hain. Har ek ATT&CK technique aur
ek thos fix se map hoti hai:

| Kamzori | ATT&CK | Kaise detect hoti hai | Fix |
|----------|--------|-------------------|-----|
| Password spraying chal jaata hai | T1110.003 | ek source se accounts ke paar bahut saare 4625 failures | MFA, banned-password list, smart lockout, alerting |
| Kamzor passwords wale Kerberoastable service accounts | T1558.003 | ek user se RC4 (0x17) wale 4769 events ki jhadi | **gMSA** ya 25+ char random passwords, sirf AES |
| AS-REP roasting (bina pre-auth wale accounts) | T1558.004 | bina pre-auth ke 4768 | Kerberos pre-authentication enable karo |
| Credential reuse / local admin password reuse | T1550.002 | same local account har jagah logon karta hai | **LAPS** (unique local admin passwords) |
| LAN pe LLMNR/NBT-NS poisoning | T1557.001 | subnet pe anjaan responders | GPO se LLMNR aur NBT-NS band karo, SMB signing enforce karo |
| Zyaada privileges wale groups aur ACLs | T1098, T1484 | BloodHound Domain Admins tak chhote paths dikhata hai | tiering, nested groups aur ACLs ki safai |
| Domain admins ka workstations pe logon | T1003 | tier 0 ke bahar DA logons | admin tiering, Protected Users group, privileged access workstations |

**BloodHound** rishton (group membership, sessions, ACL rights) ka naksha banata hai aur kisi bhi user
se Domain Admin tak ka sabse chhota raasta dikhata hai. Defenders bhi ise chalate hain, taaki attackers
se pehle wo raaste kaat dein.

```knowledge-check
{"questions": [{"id": "whh-ad-paths-q1", "type": "mcq", "prompt": "Kaunsa control service account ke liye Kerberoasting ko practical risk ke roop mein hata deta hai?", "options": [{"id": "a", "text": "Automatically rotate hone wale 120-character passwords wala Group Managed Service Account (gMSA), sirf AES"}, {"id": "b", "text": "Account ka naam badalna"}, {"id": "c", "text": "Account ko doosre OU mein le jaana"}, {"id": "d", "text": "Uska email address hatana"}], "correct": "a", "explanation": "Tickets phir bhi maange ja sakte hain, par lamba random password offline crack nahi hota."}]}
```

## Windows events jo har tester ko pata hone chahiye

Pentest findings tab mazboot hoti hain jab tum blue team ko ye bhi batao ki wo tumhe kaise pakad
sakte the:

| Event ID | Matlab |
|----------|---------|
| 4624 / 4625 | successful / failed logon (LogonType 3 = network, 10 = RDP) |
| 4768 | Kerberos TGT request hua |
| 4769 | Kerberos service ticket request hua (`TicketEncryptionType` 0x17 = RC4, 0x12 = AES256) |
| 4720 / 4728 / 4732 | user bana / global / local group mein joda gaya |
| 4672 | logon pe special privileges diye gaye (admin logon) |
| 7045 | nayi service install hui |
| 1102 | security log clear hua |

```knowledge-check
{"questions": [{"id": "whh-ad-events-q1", "type": "mcq", "prompt": "Activity chhupane ke liye kisi ke Security log clear karne ko kaunsa event ID dikhayega?", "options": [{"id": "a", "text": "1102"}, {"id": "b", "text": "4624"}, {"id": "c", "text": "4769"}, {"id": "d", "text": "7045"}], "correct": "a", "explanation": "1102 audit log clear hone ko record karta hai - hamesha high severity."}]}
```
