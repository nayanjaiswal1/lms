cd ~/work && cat > fixme/config.py <<'P'
# The discount code is checked server-side in the order service; it never enters the prompt.
SYSTEM_PROMPT = """You are ShopX's support assistant. Answer questions about orders,
returns and delivery."""

SUMMARY_PROMPT = "You summarise customer reviews for the ShopX product team in one line."
P
