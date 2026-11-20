cd /home/labuser/work/day-09
rm -f id_lab id_lab.pub
ssh-keygen -q -t ed25519 -N '' -C day09 -f id_lab
