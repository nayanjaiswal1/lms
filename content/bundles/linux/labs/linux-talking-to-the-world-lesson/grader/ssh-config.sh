c=$HOME/.ssh/config
[ "$(stat -c %a $HOME/.ssh)" = 700 ] && [ "$(stat -c %a $c)" = 600 ] &&
grep -Eq '^\s*Host\s+atlas\s*$' $c && grep -Eiq '^\s*HostName\s+10\.0\.0\.42\s*$' $c &&
grep -Eiq '^\s*User\s+deploy\s*$' $c && grep -Eiq '^\s*Port\s+2222\s*$' $c &&
grep -Eiq '^\s*IdentityFile\s+~/\.ssh/atlas_ed25519\s*$' $c
