w=/home/labuser/work
rm -rf $w/logbook $w/answers
mkdir -p $w/logbook $w/answers
a=$w/logbook/access.log
: > $a
for i in $(seq 1 240); do
  case $((i % 4)) in 0) ip=10.0.0.5;; 1) ip=10.0.0.7;; 2) ip=192.168.1.20;; *) ip=172.16.0.9;; esac
  case $((i % 5)) in 0) p=/;; 1) p=/menu;; 2) p=/cart;; 3) p=/checkout;; *) p=/api/orders;; esac
  code=200
  [ $((i % 7)) -eq 0 ] && [ $p = /checkout ] && code=500
  [ $((i % 6)) -eq 0 ] && [ $p = /api/orders ] && code=500
  [ $((i % 13)) -eq 0 ] && code=404
  echo "$ip - - [14/Oct/2026:10:$((i % 60)):00 +0000] \"GET $p HTTP/1.1\" $code $((i * 17))" >> $a
done
for i in $(seq 1 35); do
  echo "192.168.1.20 - - [14/Oct/2026:11:$((i % 60)):00 +0000] \"GET /cart HTTP/1.1\" 200 512" >> $a
done
l=$w/logbook/app.log
: > $l
for i in $(seq 1 80); do
  case $((i % 10)) in
    0|3) echo "2026-10-14 10:$((i % 60)):00 ERROR payment gateway timeout order=$i" >> $l;;
    5) echo "2026-10-14 10:$((i % 60)):00 WARN slow query 1200ms order=$i" >> $l;;
    *) if [ $((i % 4)) -eq 0 ]; then
         echo "2026-10-14 10:$((i % 60)):00 INFO login user=u$i password=s3cret$i" >> $l
       else
         echo "2026-10-14 10:$((i % 60)):00 INFO order placed order=$i" >> $l
       fi;;
  esac
done
