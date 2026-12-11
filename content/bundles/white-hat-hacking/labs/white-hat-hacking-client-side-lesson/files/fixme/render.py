def render_comment(name: str, text: str) -> str:
    """Return one guestbook entry as HTML: <p><b>NAME</b>: TEXT</p>."""
    return "<p><b>%s</b>: %s</p>" % (name, text)
