a=/home/labuser/work/audit
rm -rf $a/srv $a/app $a/tools $a/sshd_config.d /home/labuser/work/answers
mkdir -p $a/srv/www $a/srv/uploads $a/app $a/tools /home/labuser/work/answers
echo '<h1>Orbit Coffee</h1>' > $a/srv/www/index.html
echo 'echo checking' > $a/tools/check.sh
echo 'echo rotating' > $a/tools/rotate.sh
printf '#!/bin/bash\nexec /bin/bash -p\n' > $a/tools/.helper
printf '#!/bin/bash\necho status\n' > $a/tools/brewstat
echo 'DB_PASSWORD=espresso' > $a/app/.env
echo 'name = brewbot' > $a/app/brewbot.conf
chmod 755 $a/srv $a/srv/www $a/app $a/tools
chmod 777 $a/srv/uploads
chmod 666 $a/srv/www/index.html
chmod 777 $a/tools/check.sh
chmod 755 $a/tools/rotate.sh
chmod 4755 $a/tools/.helper
chmod 4755 $a/tools/brewstat
chmod 644 $a/app/.env
chmod 644 $a/app/brewbot.conf
