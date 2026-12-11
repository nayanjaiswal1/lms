cat > ~/work/fixme/files.py <<'PY'
import os


def safe_path(base: str, name: str) -> str:
    base = os.path.realpath(base)
    target = os.path.realpath(os.path.join(base, name))
    if os.path.commonpath([base, target]) != base:
        raise ValueError("path escapes base")
    return target
PY
