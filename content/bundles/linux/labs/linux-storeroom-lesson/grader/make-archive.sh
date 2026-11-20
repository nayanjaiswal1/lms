a=/home/labuser/work/backups/storeroom.tar.gz
gzip -t $a && tar -tzf $a | grep -q '^storeroom/beans/arabica.bin$' && ! tar -tzf $a | grep -q '^/\|^home/'
