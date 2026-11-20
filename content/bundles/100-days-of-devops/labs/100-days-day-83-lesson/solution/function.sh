export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cd /home/labuser/work/day-83
rm -f function.zip
(cd src && python3 -m zipfile -c ../function.zip handler.py)
cat > trust.json <<'EOF'
{"Version": "2012-10-17", "Statement": [{"Effect": "Allow", "Principal": {"Service": "lambda.amazonaws.com"}, "Action": "sts:AssumeRole"}]}
EOF
aws iam create-role --role-name orders-fn-role --assume-role-policy-document file://trust.json >/dev/null 2>&1 || true
aws iam update-assume-role-policy --role-name orders-fn-role --policy-document file://trust.json
ARN=$(aws iam get-role --role-name orders-fn-role --query Role.Arn --output text)
if aws lambda get-function --function-name orders-fn >/dev/null 2>&1; then
  aws lambda update-function-code --function-name orders-fn --zip-file fileb://function.zip >/dev/null
  aws lambda update-function-configuration --function-name orders-fn --runtime python3.12 --handler handler.handle --role $ARN --timeout 15 --memory-size 256 --environment 'Variables={QUEUE_NAME=orders,LOG_LEVEL=info}' >/dev/null
else
  aws lambda create-function --function-name orders-fn --runtime python3.12 --handler handler.handle --role $ARN --timeout 15 --memory-size 256 --zip-file fileb://function.zip --environment 'Variables={QUEUE_NAME=orders,LOG_LEVEL=info}' >/dev/null
fi
