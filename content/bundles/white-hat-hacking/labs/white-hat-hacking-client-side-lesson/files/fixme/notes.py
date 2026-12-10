class Forbidden(Exception):
    pass


def get_note(current_user_id: int, note_id: int, notes: dict) -> dict:
    """Return the note with note_id for the logged-in user.

    notes maps id -> {"owner": user_id, "text": str}. Raise KeyError when the note does not exist.
    """
    return notes[note_id]
