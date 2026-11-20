cat > /home/labuser/work/scripts/greet.sh <<'EOF'
#!/bin/bash
set -euo pipefail
if [ $# -lt 1 ]; then
  echo "Usage: greet.sh NAME" >&2
  exit 1
fi
echo "Hello, $1! Welcome to Atlas."
EOF
chmod +x /home/labuser/work/scripts/greet.sh
