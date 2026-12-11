cd /home/labuser/work/fixme && python3 - <<'PY'
from render import render_comment
out = render_comment("<i>x</i>", "<script>alert(1)</script> & \"q\" 'r'")
assert "<script" not in out and "<i>" not in out, out
assert "&lt;script&gt;" in out and "&amp;" in out, out
assert render_comment("Ravi", "Love the chai!") == "<p><b>Ravi</b>: Love the chai!</p>"
PY
