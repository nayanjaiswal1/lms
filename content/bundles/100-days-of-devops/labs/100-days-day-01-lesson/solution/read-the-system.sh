D=/home/labuser/work/day-01
{
  echo "shell=$(grep '^labuser:' /etc/passwd | cut -d: -f7)"
  echo "version=$(. /etc/os-release; echo $VERSION_ID)"
  echo "etc_dirs=$(find /etc -mindepth 1 -maxdepth 1 -type d | wc -l)"
} > $D/fs.txt
