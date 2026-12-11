cat > ~/work/answers/report.md <<'MD'
# Executive Summary
An unauthenticated attacker could take full control of the ShopX shop database. Two further issues expose customer notes and let attackers run script in staff browsers.

## F1 SQL injection in login
Severity: Critical (9.8)
Evidence: POST /login with username admin'-- logged in as admin (see evidence-redacted.json).
Impact: Full read and write access to all shop data.
Remediation: Use parameterized queries; remove verbose SQL errors.

## F2 IDOR in notes API
Severity: Medium (6.5)
Evidence: GET /api/notes/1 as priya returned the admin's note.
Impact: Any user can read every user's notes.
Remediation: Scope note lookups to the session user.

## F3 Stored XSS in guestbook
Severity: Medium
Evidence: A script tag posted to /guestbook is served back unescaped.
Impact: Script runs in every visitor's session.
Remediation: HTML-encode output; add a Content-Security-Policy.
MD
