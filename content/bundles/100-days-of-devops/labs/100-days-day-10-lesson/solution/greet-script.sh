cat > /home/labuser/work/day-10/greet.sh <<'S'
#!/bin/bash
if [ "$#" -gt 1 ]; then
  echo "usage: greet.sh [name]" >&2
  exit 2
fi
echo "Hello, ${1:-world}!"
S
chmod +x /home/labuser/work/day-10/greet.sh
