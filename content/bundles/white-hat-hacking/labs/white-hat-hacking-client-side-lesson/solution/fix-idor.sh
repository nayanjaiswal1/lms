cat > ~/work/fixme/notes.py <<'PY'
class Forbidden(Exception):
    pass


def get_note(current_user_id: int, note_id: int, notes: dict) -> dict:
    note = notes[note_id]
    if note["owner"] != current_user_id:
        raise Forbidden()
    return note
PY
