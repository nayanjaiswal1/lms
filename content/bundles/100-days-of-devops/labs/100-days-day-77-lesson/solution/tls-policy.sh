export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cd /home/labuser/work/day-77
cat > policy.json <<'EOF'
{"Version": "2012-10-17", "Statement": [{
  "Sid": "DenyInsecureTransport", "Effect": "Deny", "Principal": "*", "Action": "s3:*",
  "Resource": ["arn:aws:s3:::mf-assets", "arn:aws:s3:::mf-assets/*"],
  "Condition": {"Bool": {"aws:SecureTransport": "false"}}
}]}
EOF
aws s3api put-bucket-policy --bucket mf-assets --policy file://policy.json