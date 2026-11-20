D=/home/labuser/work/day-88/svc
printf 'Flask==3.0.3\nWerkzeug==3.0.6\necdsa==0.19.0\n' > "$D/requirements.txt"
EXP=$(date -d '+60 days' +%F)
cat > "$D/.trivyignore.yaml" <<EOT
vulnerabilities:
  - id: CVE-2024-23342
    statement: "No fixed ecdsa release exists; used only to verify signatures, not to sign. Review again when a patch ships."
    expired_at: $EXP
EOT