cd ~/work && cat > fixme/render.py <<'P'
import html


def render_reply(text):
    """Return HTML for showing the assistant's reply in the support dashboard."""
    return '<div class="bot">' + html.escape(text) + "</div>"
P
