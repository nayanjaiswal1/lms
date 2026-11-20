cd /home/labuser/work/day-09
rm -f hostkey hostkey.pub
ssh-keygen -q -t ed25519 -N '' -f hostkey
cp id_lab.pub authorized_keys
chmod 600 authorized_keys
