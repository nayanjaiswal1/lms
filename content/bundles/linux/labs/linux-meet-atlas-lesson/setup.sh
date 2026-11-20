w=/home/labuser/work
rm -rf $w/atlas $w/answers
mkdir -p $w/atlas/etc/brewbot $w/atlas/var/log/old/.archive $w/atlas/home/tom $w/atlas/srv/brewbot
echo "port = 8080" > $w/atlas/etc/brewbot/brewbot.conf
echo "Welcome to atlas. Look deeper - and look for what is hidden." > $w/atlas/home/tom/README
echo "nothing here, keep going" > $w/atlas/var/log/old/notes.txt
echo "If you found this, the codeword is RISTRETTO" > $w/atlas/var/log/old/.archive/.tom-note
