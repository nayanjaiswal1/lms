cd /home/labuser/work/fixme && python3 - <<'PY'
import notes
N = {1: {"owner": 1, "text": "a"}, 2: {"owner": 2, "text": "b"}}
assert notes.get_note(2, 2, N)["text"] == "b"
try:
    notes.get_note(2, 1, N); raise SystemExit("other user's note returned")
except notes.Forbidden:
    pass
try:
    notes.get_note(2, 99, N); raise SystemExit("missing note returned")
except KeyError:
    pass
PY
