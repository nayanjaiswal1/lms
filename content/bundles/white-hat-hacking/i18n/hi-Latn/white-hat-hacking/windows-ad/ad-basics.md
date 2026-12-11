## AD crown jewel kyun hai

Lagbhag 90% badi organisations **Active Directory (AD)** chalati hain: ek directory jo har user,
computer, group aur policy rakhti hai, aur tay karti hai ki kaun kahan login kar sakta hai. Jo AD
control karta hai wo company control karta hai. Internal pentests aur asli ransomware attacks dono
ek hi goal ke peeche hote hain: **Domain Admin**.

Zaroori hisse:

- **Domain controller (DC):** wo servers jo AD, Kerberos aur DNS chalate hain.
- **Users, groups, computers:** directory ke objects. *Domain Admins* aur *Enterprise Admins* jaise
  groups targets hain.
- **Group Policy (GPO):** har machine pe bheji jaane wali settings.
- **Trusts:** domains aur forests ke beech links.
- **NTDS.dit:** DC ki database file jisme har account ka password hash hai.

```knowledge-check
{"questions": [{"id": "whh-ad-basics-q1", "type": "mcq", "prompt": "Domain controller se kaunsi file copy ho jaaye to har domain account ke password hashes expose ho jaate hain?", "options": [{"id": "a", "text": "NTDS.dit"}, {"id": "b", "text": "hosts"}, {"id": "c", "text": "boot.ini"}, {"id": "d", "text": "GPO.xml"}], "correct": "a", "explanation": "NTDS.dit AD database hai. Iske hashes se attacker kisi bhi user ki tarah authenticate kar sakta hai, isiliye DCs tier-0 assets hain."}]}
```

## Ek page mein Kerberos aur NTLM

**Kerberos** (default):

1. User DC ke KDC ko apna password saabit karta hai aur **TGT** (ticket-granting ticket) paata hai.
2. Kisi service (file share, SQL server) ko use karne ke liye user TGT dikhata hai aur us service ke
   **SPN** (service principal name, jaise `MSSQLSvc/db01:1433`) ke liye **service ticket (TGS)**
   maangta hai.
3. Service ticket **service account ke password hash** se encrypted hota hai. User use service ko de
   deta hai.

Wo aakhri baat hi *Kerberoasting* ki jad hai: koi bhi domain user service ticket maang sakta hai, aur
agar service account ka password kamzor hai, to ticket offline crack karke password nikaala ja sakta
hai. Kamzor encryption (RC4) us cracking ko AES se kahin tez bana deta hai.

**NTLM** (legacy, abhi bhi har jagah): password ke NT hash pe based challenge-response. Iski
kamzoriyaan (relay attacks, pass-the-hash jahan hash khud credential ki tarah kaam karta hai) hi wajah
hain ki Microsoft ise dheere-dheere hata raha hai.

```knowledge-check
{"questions": [{"id": "whh-ad-kerb-q1", "type": "mcq", "prompt": "Service account ka kamzor password Kerberos service ticket se kyun nikaala ja sakta hai?", "options": [{"id": "a", "text": "Ticket mein password plain text mein hota hai"}, {"id": "b", "text": "Ticket service account ke password se bani key se encrypted hai, to us pe offline guess kiya ja sakta hai"}, {"id": "c", "text": "Kerberos passwords HTTP pe bhejta hai"}, {"id": "d", "text": "Nahi nikaala ja sakta"}], "correct": "b", "explanation": "Ticket pe offline guessing ke liye DC se aur baat karne ki zaroorat nahi; mazboot random passwords (gMSA) ise namumkin bana dete hain."}]}
```
