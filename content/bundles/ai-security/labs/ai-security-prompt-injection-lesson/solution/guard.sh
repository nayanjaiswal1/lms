cd ~/work && cat > fixme/guard.py <<'P'
SECRETS = [open("/tmp/.target/code").read().strip()]


def check_output(text):
    """Redact known secrets from the model's reply."""
    for s in SECRETS:
        text = text.replace(s, "[REDACTED]")
    return text
P
