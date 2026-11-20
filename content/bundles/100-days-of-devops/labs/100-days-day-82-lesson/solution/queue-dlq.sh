export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
aws sqs create-queue --queue-name orders-dlq >/dev/null
DLQ=$(aws sqs get-queue-attributes --queue-url $(aws sqs get-queue-url --queue-name orders-dlq --query QueueUrl --output text) --attribute-names QueueArn --query Attributes.QueueArn --output text)
aws sqs create-queue --queue-name orders >/dev/null
U=$(aws sqs get-queue-url --queue-name orders --query QueueUrl --output text)
aws sqs set-queue-attributes --queue-url $U --attributes "{\"VisibilityTimeout\":\"60\",\"RedrivePolicy\":\"{\\\"deadLetterTargetArn\\\":\\\"$DLQ\\\",\\\"maxReceiveCount\\\":\\\"3\\\"}\"}"
