## Ye kaise hota hai

Jo apps user input ke saath "bas ek command chala dete hain", wo use shell ko de dete hain:

```text
os.system("ping -c 1 " + host)
subprocess.run(f"convert {filename} out.png", shell=True)
exec(`nslookup ${domain}`)            // Node child_process.exec
```

Shell metacharacters ko interpret karta hai, to input extra commands ban jaata hai:

| Payload | Asar |
|---------|--------|
| `127.0.0.1; id` | ping ke baad `id` chalata hai |
| `127.0.0.1 && id` | ping succeed ho to `id` chalata hai |
| `127.0.0.1 \| id` | `id` mein pipe karta hai |
| `$(id)` ya `` `id` `` | command substitution |
| newline (`%0a`) | nayi command shuru karta hai |

Jab output nahi dikhta (blind injection), testers delay (`; sleep 5`) ya apne control wale server
ko outbound request se confirm karte hain.

```knowledge-check
{"questions": [{"id": "whh-cmdi-meta-q1", "type": "mcq", "prompt": "App subprocess.run('nslookup ' + d, shell=True) chalata hai. Kaunsa input bina output dekhe injection saabit karta hai?", "options": [{"id": "a", "text": "example.com"}, {"id": "b", "text": "example.com; sleep 5"}, {"id": "c", "text": "' OR 1=1--"}, {"id": "d", "text": "<script>alert(1)</script>"}], "correct": "b", "explanation": "5 second zyaada lene wala response saabit karta hai ki shell ne tumhari command chalayi. Baaki doosri bug classes hain."}]}
```

## Ise theek karna

1. Jab library maujood ho to **shell mat bulao** (`nslookup` ki jagah DNS library, `convert` ki
   jagah image library).
2. **Bina shell ke argument list do:**
   `subprocess.run(["ping", "-c", "1", host])`, Node mein `execFile`, Go mein
   `exec.Command("ping", "-c", "1", host)`. Shell nahi to `;` aur `$( )` bas characters hain.
3. Value ko jo honi chahiye usse **validate** karo (IP address, hostname pattern) aur `-` se shuru
   hone wali values reject karo, jo option ban sakti hain (argument injection, jaise
   `--output=/etc/...`).
4. Service ko low-privilege user se container mein chalao jahan secrets idhar-udhar na pade hon.

```knowledge-check
{"questions": [{"id": "whh-cmdi-fix-q1", "type": "mcq", "prompt": "subprocess.run(['tar', 'czf', 'out.tgz', name]) pe switch karne ke baad malicious name abhi bhi kya kar sakta hai?", "options": [{"id": "a", "text": "Kuch bhi nahi"}, {"id": "b", "text": "--checkpoint-action=... jaise options inject kar sakta hai kyunki tar - se shuru hone wale arguments parse karta hai"}, {"id": "c", "text": "; commands chala sakta hai"}, {"id": "d", "text": "SQL injection"}], "correct": "b", "explanation": "Shell na hone se metacharacters rukte hain, par program khud options parse karta hai. Shuru ka '-' reject karo ya user values se pehle '--' lagao."}]}
```
