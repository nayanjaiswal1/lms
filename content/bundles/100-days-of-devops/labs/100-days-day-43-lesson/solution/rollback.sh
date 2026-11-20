cd /home/labuser/work
helm upgrade legacy ./legacy -n d43 --set image.tag=1.99 >/dev/null
helm rollback legacy 1 -n d43 >/dev/null
