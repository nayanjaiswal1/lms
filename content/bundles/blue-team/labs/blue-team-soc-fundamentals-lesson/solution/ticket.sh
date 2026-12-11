cd ~/work && cat > answers/triage.md <<'T'
## Summary
Password guessing from 185.220.101.4 led to VPN access as neha, encoded PowerShell on ws-17, and a new admin (support2) on dc01.
## Severity
Critical - tier 0 asset affected.
## ATT&CK
T1110 Brute Force, T1078 Valid Accounts, T1059.001 PowerShell, T1136.001 Create Local Account.
## Affected
neha, ws-17, svc_helpdesk, dc01, vpn01.
## Next steps
Disable neha and support2, reset svc_helpdesk, isolate ws-17, block 185.220.101.4, open an incident.
T
