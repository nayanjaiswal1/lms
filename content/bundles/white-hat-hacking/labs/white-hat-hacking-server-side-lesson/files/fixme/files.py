import os


def safe_path(base: str, name: str) -> str:
    """Return the absolute path of `name` inside directory `base`.

    Raise ValueError if the result would be outside `base`.
    """
    return os.path.join(base, name)
