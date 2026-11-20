export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cd /home/labuser/work/day-77
cat > lifecycle.json <<'EOF'
{"Rules": [
  {"ID": "expire-logs", "Status": "Enabled", "Filter": {"Prefix": "logs/"}, "Expiration": {"Days": 30}},
  {"ID": "trim-old-versions", "Status": "Enabled", "Filter": {}, "NoncurrentVersionExpiration": {"NoncurrentDays": 14}}
]}
EOF
aws s3api put-bucket-lifecycle-configuration --bucket mf-assets --lifecycle-configuration file://lifecycle.json
