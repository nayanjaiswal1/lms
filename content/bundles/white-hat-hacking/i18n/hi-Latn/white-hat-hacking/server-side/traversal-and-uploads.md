## Path traversal

Jab app user input se file path banata hai, to `../` tay kiye gaye folder se bahar nikal jaata hai:

```
/download?file=invoice.pdf          -> /srv/app/public/invoice.pdf
/download?file=../config/.env       -> /srv/app/config/.env
/download?file=../../../../etc/passwd
```

Naive filters bypass karne wale variations: URL encoding (`%2e%2e%2f`), double encoding
(`%252e%252e%252f`), Windows pe backslashes (`..\..\`), absolute paths (`/etc/passwd`; Python mein
`os.path.join(base, "/etc/passwd")` base ko phenk deta hai), aur `....//` jab filter `../` ko ek
baar hataata hai.

Impact saabit karne wali keemti files: app ka apna config aur `.env`, source code,
`/proc/self/environ` (environment variables), cloud credential files.

```knowledge-check
{"questions": [{"id": "whh-trav-basic-q1", "type": "mcq", "prompt": "Ek filter file parameter se har '../' ek baar hata deta hai. Kaunsa input phir bhi folder se bahar nikalta hai?", "options": [{"id": "a", "text": "..%00/"}, {"id": "b", "text": "....//....//etc/passwd"}, {"id": "c", "text": "./etc/passwd"}, {"id": "d", "text": "etc/passwd"}], "correct": "b", "explanation": "'....//' se '../' hatao to '../' bachta hai. Single-pass stripping filters classic bypasses hain."}]}
```

**Fix:** jab ho sake users se path lo hi mat (id ko file se map karo). Warna final path resolve karo
(`realpath`) aur check karo ki wo abhi bhi base directory ke andar hai, aur low-privilege user se
serve karo.

## Unrestricted file upload

Upload features teen tarah se bigadte hain:

1. **Executable upload:** web root ke andar save hui `.php`, `.jsp` ya `.aspx` server chala deta
   hai, jisse remote code execution milta hai.
2. **Stored XSS:** main domain se serve hui `.html` ya `.svg` us origin mein script chalati hai.
3. **Path tricks:** `../../app/config.py` jaisa file name code overwrite kar deta hai.

Kamzor checks jinhe attackers bypass karte hain: `Content-Type` header pe bharosa (client ke control
mein), sirf extension ka aakhri hissa check karna (`shell.php.jpg`, `shell.pHp`), akele magic-byte
checks (valid GIF header ke baad code).

**Fix:** uploads web root ke bahar ya object storage mein rakho, apne random file names banao,
extensions allowlist karo *aur* content validate karo, alag domain se
`Content-Disposition: attachment` ke saath serve karo, aur size limits lagao.

```knowledge-check
{"questions": [{"id": "whh-upload-fix-q1", "type": "mcq", "prompt": "Kaunsa ek change upload ki gayi files ke execute hone ka risk sabse zyaada kam karta hai?", "options": [{"id": "a", "text": "Content-Type header check karo"}, {"id": "b", "text": "Uploads web root ke bahar (ya object storage mein) random naamon se rakho, downloads ki tarah serve karo"}, {"id": "c", "text": "shell.php naam ki files block karo"}, {"id": "d", "text": "Uploads 10 MB tak limit karo"}], "correct": "b", "explanation": "Agar server upload ki gayi files ko kabhi code nahi maanta aur attackers naam nahi chun sakte, to execution ka raasta khatam."}]}
```
