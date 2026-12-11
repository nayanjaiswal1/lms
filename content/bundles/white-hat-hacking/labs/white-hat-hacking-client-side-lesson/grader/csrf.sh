f=/home/labuser/work/csrf.html; [ -f "$f" ] || exit 1
tr -d '\n' < "$f" | grep -Eiq '<form[^>]*method=["'"'"']?post' &&
grep -Eiq 'action=["'"'"']?http://127\.0\.0\.1:8080/account/email' "$f" &&
grep -Eiq 'name=["'"'"']?email' "$f" && grep -qi 'attacker@evil.test' "$f" &&
grep -Eiq '\.submit\(\)|requestSubmit\(\)' "$f"
