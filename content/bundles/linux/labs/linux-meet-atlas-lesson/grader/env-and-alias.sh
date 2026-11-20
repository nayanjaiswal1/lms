[ "$(bash -ic 'echo $ATLAS_ROLE' 2>/dev/null)" = apprentice ] &&
bash -ic 'alias atlas' 2>/dev/null | grep -q 'cd /home/labuser/work/atlas'
