export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cd /home/labuser/work/day-83
aws sqs create-queue --queue-name orders-dlq >/dev/null
aws sqs create-queue --queue-name orders-q >/dev/null
DU=$(aws sqs get-queue-url --queue-name orders-dlq --query QueueUrl --output text)
QU=$(aws sqs get-queue-url --queue-name orders-q --query QueueUrl --output text)
DA=$(aws sqs get-queue-attributes --queue-url $DU --attribute-names QueueArn --query Attributes.QueueArn --output text)
QA=$(aws sqs get-queue-attributes --queue-url $QU --attribute-names QueueArn --query Attributes.QueueArn --output text)
python3 - "$DA" > attrs.json <<'PY'
import json, sys
print(json.dumps({"VisibilityTimeout": "90", "RedrivePolicy": json.dumps({"deadLetterTargetArn": sys.argv[1], "maxReceiveCount": "3"})}))
PY
aws sqs set-queue-attributes --queue-url $QU --attributes file://attrs.json
for p in $(aws iam list-role-policies --role-name orders-fn-role --query 'PolicyNames[]' --output text); do aws iam delete-role-policy --role-name orders-fn-role --policy-name $p; done
cat > sqs-policy.json <<EOF
{"Version": "2012-10-17", "Statement": [{"Effect": "Allow", "Action": ["sqs:ReceiveMessage", "sqs:DeleteMessage", "sqs:GetQueueAttributes"], "Resource": "$QA"}]}
EOF
aws iam put-role-policy --role-name orders-fn-role --policy-name sqs-read --policy-document file://sqs-policy.json
for u in $(aws lambda list-event-source-mappings --event-source-arn $QA --query 'EventSourceMappings[].UUID' --output text); do aws lambda delete-event-source-mapping --uuid $u >/dev/null; done
aws lambda create-event-source-mapping --function-name orders-fn:live --event-source-arn $QA --batch-size 5 >/dev/null
aws lambda put-function-concurrency --function-name orders-fn --reserved-concurrent-executions 2 >/dev/null