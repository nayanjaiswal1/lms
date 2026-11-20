cd /home/labuser/work/day-61
cat > peek.sh <<'EOF'
#!/bin/bash
terraform -chdir=/home/labuser/work/day-61/lockdemo plan -lock=false -input=false -no-color -out=peek.tfplan
EOF