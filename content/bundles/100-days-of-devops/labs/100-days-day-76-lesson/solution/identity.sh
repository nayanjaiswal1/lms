export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
aws iam create-group --group-name ci-runners >/dev/null 2>&1 || true
aws iam create-user --user-name ci-bot >/dev/null 2>&1 || true
aws iam add-user-to-group --group-name ci-runners --user-name ci-bot
for k in $(aws iam list-access-keys --user-name ci-bot --query 'AccessKeyMetadata[].AccessKeyId' --output text); do aws iam delete-access-key --user-name ci-bot --access-key-id $k; done
aws iam create-access-key --user-name ci-bot --query AccessKey.AccessKeyId --output text > /home/labuser/work/day-76/ci-bot.keyid
