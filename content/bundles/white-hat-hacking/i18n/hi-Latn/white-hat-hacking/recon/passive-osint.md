## Pehle passive: bina chhooe seekho

Passive reconnaissance target ko ek bhi packet bheje bina jaankari jama karta hai. Ye khamosh hai,
engagement shuru hone se pehle bhi legal hai, aur aksar poora attack surface dhoondh leta hai.

Kya dhoondhte ho:

- **Domains aur subdomains:** har `*.target.com` ek bhoola hua server ho sakta hai. `staging.`,
  `dev.`, `old.`, `vpn.`, `jenkins.` sona hain.
- **IP ranges aur hosting:** kya kahan host hai (cloud, apna data centre, CDN).
- **Log aur emails:** naming format (`first.last@`), phishing scenarios aur username lists ke liye.
- **Technology:** frameworks, versions, third-party services.
- **Leak hue secrets:** public GitHub repos, pastes, purane builds mein API keys.

```knowledge-check
{"questions": [{"id": "whh-osint-passive-q1", "type": "mcq", "prompt": "Inme se kaunsa passive reconnaissance hai?", "options": [{"id": "a", "text": "Target ki IP range pe nmap chalana"}, {"id": "b", "text": "Target ke subdomains ke liye certificate transparency logs search karna"}, {"id": "c", "text": "Target ki website pe directories brute-force karna"}, {"id": "d", "text": "Phishing email bhejna"}], "correct": "b", "explanation": "CT logs public third-party data hain; target ko tumhari query kabhi nahi dikhti. Baaki sab target ya uske logon ko traffic bhejte hain."}]}
```

## OSINT toolbox

| Source | Kya deta hai | Kaise |
|--------|---------------|-----|
| Certificate transparency | Har hostname jise kabhi TLS cert mila | `crt.sh/?q=%25.target.com` |
| DNS | Mail servers, SPF (SaaS vendors list karta hai), TXT verification records | `dig target.com ANY`, `dig MX`, `dig TXT` |
| WHOIS / RDAP | Registrar, dates, kabhi org contacts aur IP owner | `whois target.com`, `whois 203.0.113.10` |
| Search engines | Exposed files aur panels | Google dorks (neeche) |
| GitHub / GitLab | Code, configs, leak hui keys | org search, `gitleaks`, `trufflehog` |
| Wayback Machine | Purane pages, hataye gaye endpoints, API routes wala purana JS | `web.archive.org/web/*/target.com/*` |
| Shodan / Censys | Poore internet ke scan results: open ports, banners | `org:"Target"`, `ssl:"target.com"` |
| LinkedIn, job posts | Tech stack ("hum Kafka, Jenkins, Okta use karte hain") | manual |

**Google dorks** search results ko ekdam sateek filter karte hain:

```
site:target.com -www          # www ke alawa subdomains
site:target.com ext:sql OR ext:bak OR ext:env
site:target.com inurl:admin
site:github.com "target.com" password
intitle:"index of" site:target.com
```

```knowledge-check
{"questions": [{"id": "whh-osint-tools-q1", "type": "mcq", "prompt": "Company ka SPF record 'v=spf1 include:_spf.google.com include:sendgrid.net ~all' hai. Tum kya seekhte ho?", "options": [{"id": "a", "text": "Kuch kaam ka nahi"}, {"id": "b", "text": "Wo Google Workspace aur SendGrid se mail bhejte hain - phishing pretexts aur account checks ke likely targets"}, {"id": "c", "text": "Unka web server Google hai"}, {"id": "d", "text": "Unka DNS SendGrid pe hosted hai"}], "correct": "b", "explanation": "SPF batata hai domain ke liye kaun mail bhej sakta hai, jisse company ke SaaS providers pata chalte hain."}]}
```

## Public code mein secrets

Developers roz public repos mein secrets push karte hain: AWS keys, database URLs, Slack tokens.
Git history rakhta hai, to baad ke commit mein "hatayi gayi" key abhi bhi wahan hai. Inhe dhoondhne
wale tools:

```bash
gitleaks detect --source ./cloned-repo -v      # poori history scan karta hai
git log -p | grep -iE 'password|secret|api_key|AKIA'
```

White hat ke roop mein, agar tumhe in-scope company ke public repo mein live key mile, to turant
report karo; rules jitna allow karein usse aage use mat karo. Defender ke roop mein, leak hui key ko
**rotate** karna zaroori hai, sirf repo se delete karna nahi.

```knowledge-check
{"questions": [{"id": "whh-osint-secrets-q1", "type": "mcq", "prompt": "Ek developer ne AWS key commit ki, phir agle commit mein delete kar di. Sahi fix kya hai?", "options": [{"id": "a", "text": "Kuch nahi, delete ho gayi"}, {"id": "b", "text": "Repo private kar do"}, {"id": "c", "text": "Key revoke aur rotate karo, phir misuse ke liye AWS logs check karo"}, {"id": "d", "text": "History rewrite karne ke liye force-push karo aur wahin ruk jao"}], "correct": "c", "explanation": "Key git history mein hai aur bots ne shayad minutes mein scrape kar li. Sirf revoke karna hi risk hatata hai; logs batate hain ki abuse hua ya nahi."}]}
```
