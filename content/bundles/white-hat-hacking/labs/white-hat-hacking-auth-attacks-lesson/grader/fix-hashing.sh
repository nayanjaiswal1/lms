cd /home/labuser/work/fixme && python3 - <<'PY'
import inspect, passwords as p
a, b = p.hash_password("monkey123"), p.hash_password("monkey123")
assert a != b, "same password must give different stored values (salt)"
assert "monkey123" not in a
assert p.verify_password("monkey123", a) and p.verify_password("monkey123", b)
assert not p.verify_password("monkey124", a)
src = inspect.getsource(p)
assert "md5" not in src.lower() and "sha1(" not in src.lower()
assert any(k in src for k in ("scrypt", "pbkdf2_hmac", "bcrypt", "argon2"))
PY
