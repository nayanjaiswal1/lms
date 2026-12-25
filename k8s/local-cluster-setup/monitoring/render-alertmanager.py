"""Fills the mail account into alertmanager.yaml (stdin to stdout) from SMTP_USER, ALERT_EMAIL and EMAIL_FROM."""
import json
import os
import re
import sys

text = sys.stdin.read()
for key, env in (("smtp_auth_username", "SMTP_USER"), ("to", "ALERT_EMAIL"), ("smtp_from", "EMAIL_FROM")):
    value = os.environ.get(env, "")
    if not value and env == "EMAIL_FROM":
        continue
    if not value:
        sys.exit(f"{env} is empty")
    text, found = re.subn(rf"(?m)^(\s*(?:- )?{key}: ).*$", lambda m: m[1] + json.dumps(value), text)
    if found != 1:
        sys.exit(f"alertmanager.yaml has {found} '{key}' lines, expected 1")
sys.stdout.write(text)
