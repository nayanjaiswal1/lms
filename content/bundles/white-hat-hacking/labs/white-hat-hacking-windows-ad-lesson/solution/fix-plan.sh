cat > ~/work/answers/remediation.md <<'MD'
# Remediation
1. Reset the helpdesk account password, revoke its sessions, and review what it accessed.
2. Move service accounts to gMSA (or 25+ character random passwords), starting with svc_sql, and remove svc_sql from admin groups.
3. Disable RC4 for Kerberos and enforce AES on all service accounts.
4. Add MFA for remote access and alert on password spraying (many 4625s from one source) and RC4 4769 bursts.
MD
