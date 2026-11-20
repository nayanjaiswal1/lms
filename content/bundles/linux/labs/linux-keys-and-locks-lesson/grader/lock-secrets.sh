f=/home/labuser/work/keys/secrets.env
grep -qx 'DB_PASSWORD=espresso' $f && [ "$(stat -c %a $f)" = 600 ]
