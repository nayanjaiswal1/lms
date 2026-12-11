cd ~/work && python3 - <<'PY' > answers/jwt-secret.txt
import jwt
t = open("token.txt").read().strip()
for w in open("wordlist.txt").read().split():
    try:
        jwt.decode(t, w, algorithms=["HS256"]); print(w); break
    except jwt.PyJWTError:
        pass
PY
