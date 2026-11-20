export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cd /home/labuser/work/day-76
cat > trust.json <<'EOF'
{"Version": "2012-10-17", "Statement": [{"Effect": "Allow", "Principal": {"Service": "ec2.amazonaws.com"}, "Action": "sts:AssumeRole"}]}
EOF
cat > perm.json <<'EOF'
{"Version": "2012-10-17", "Statement": [
  {"Effect": "Allow", "Action": "s3:GetObject", "Resource": "arn:aws:s3:::data-lake/*"},
  {"Effect": "Deny", "Action": "s3:GetObject", "Resource": "arn:aws:s3:::data-lake/private/*"}
]}
EOF
for p in $(aws iam list-role-policies --role-name app-role --query 'PolicyNames[]' --output text 2>/dev/null); do aws iam delete-role-policy --role-name app-role --policy-name $p; done
for p in $(aws iam list-attached-role-policies --role-name app-role --query 'AttachedPolicies[].PolicyArn' --output text 2>/dev/null); do aws iam detach-role-policy --role-name app-role --policy-arn $p; done
aws iam delete-role --role-name app-role >/dev/null 2>&1 || true
aws iam create-role --role-name app-role --assume-role-policy-document file://trust.json >/dev/null
aws iam put-role-policy --role-name app-role --policy-name read-lake --policy-document file://perm.json