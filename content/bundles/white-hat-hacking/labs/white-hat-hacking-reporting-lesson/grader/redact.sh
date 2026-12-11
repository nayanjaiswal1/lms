f=/home/labuser/work/answers/evidence-redacted.json; [ -f $f ] && ! grep -q 7f3a9c1e5b $f &&
jq -e '.leaked_row.user == "admin" and .response_status == 200 and (.leaked_row | has("api_key")) and (.leaked_row | has("email"))' $f >/dev/null
