export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
T=$(aws sns create-topic --name order-events --query TopicArn --output text)
for n in billing-q shipping-q; do
  S=$(aws sns subscribe --topic-arn $T --protocol sqs --notification-endpoint arn:aws:sqs:us-east-1:123456789012:$n --query SubscriptionArn --output text)
  aws sns set-subscription-attributes --subscription-arn $S --attribute-name RawMessageDelivery --attribute-value true
done
