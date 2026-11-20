export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cat > /home/labuser/work/day-76/ci-policy.json <<'EOF'
{
  "Version": "2012-10-17",
  "Statement": [
    {"Effect": "Allow", "Action": ["s3:GetObject", "s3:PutObject"], "Resource": "arn:aws:s3:::build-artifacts/*"},
    {"Effect": "Allow", "Action": "s3:ListBucket", "Resource": "arn:aws:s3:::build-artifacts"}
  ]
}
EOF
A=arn:aws:iam::123456789012:policy/ci-artifacts
aws iam detach-group-policy --group-name ci-runners --policy-arn $A >/dev/null 2>&1 || true
aws iam delete-policy --policy-arn $A >/dev/null 2>&1 || true
aws iam create-policy --policy-name ci-artifacts --policy-document file:///home/labuser/work/day-76/ci-policy.json >/dev/null
aws iam attach-group-policy --group-name ci-runners --policy-arn $A
