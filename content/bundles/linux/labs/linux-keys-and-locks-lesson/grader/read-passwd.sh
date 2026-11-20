want="$(id -u labuser) $(getent passwd labuser | cut -d: -f7)"
[ "$(head -1 /home/labuser/work/answers/passwd-check.txt | tr -s ' ' | sed 's/ *$//')" = "$want" ]
