export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
aws lambda update-function-configuration --function-name orders-fn --environment 'Variables={QUEUE_NAME=orders,LOG_LEVEL=info}' >/dev/null
A=$(aws lambda publish-version --function-name orders-fn --query Version --output text)
aws lambda update-function-configuration --function-name orders-fn --environment 'Variables={QUEUE_NAME=orders,LOG_LEVEL=debug}' >/dev/null
B=$(aws lambda publish-version --function-name orders-fn --query Version --output text)
R="{\"AdditionalVersionWeights\":{\"$B\":0.1}}"
if aws lambda get-alias --function-name orders-fn --name live >/dev/null 2>&1; then
  aws lambda update-alias --function-name orders-fn --name live --function-version $A --routing-config "$R" >/dev/null
else
  aws lambda create-alias --function-name orders-fn --name live --function-version $A --routing-config "$R" >/dev/null
fi
