w=/home/labuser/work
rm -rf $w/storeroom $w/backups $w/unpacked $w/answers $w/delivery.tar.gz
mkdir -p $w/storeroom/beans $w/storeroom/cups $w/storeroom/syrups $w/answers
head -c 3145728 /dev/urandom > $w/storeroom/beans/arabica.bin
head -c 204800 /dev/urandom > $w/storeroom/cups/paper.bin
head -c 1048576 /dev/urandom > $w/storeroom/syrups/vanilla.bin
t=$(mktemp -d)
mkdir -p $t/delivery
echo "20 bags arabica, 5 boxes cups, 3 bottles vanilla" > $t/delivery/manifest.txt
echo "paid" > $t/delivery/invoice.txt
tar -czf $w/delivery.tar.gz -C $t delivery
rm -rf $t
