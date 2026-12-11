cd ~/work && cat > answers/report.txt <<'R'
LLM01: public reviews are retrieved into prompts - indirect prompt injection
LLM03: model pulled from an unknown uploader with no sha256 pin
LLM05: reply rendered with innerHTML - XSS
LLM06: issue_refund and send_email run without confirmation
LLM07: override code stored in the system prompt
LLM10: no token or rate limits
R
