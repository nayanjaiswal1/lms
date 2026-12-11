import hashlib


def hash_password(password: str) -> str:
    """Return a string to store in the database for this password."""
    return hashlib.md5(password.encode()).hexdigest()


def verify_password(password: str, stored: str) -> bool:
    """Return True when password matches the stored value."""
    return hash_password(password) == stored
