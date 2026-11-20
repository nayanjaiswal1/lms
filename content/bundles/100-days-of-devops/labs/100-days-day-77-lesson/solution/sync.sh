export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cd /home/labuser/work/day-77
aws s3 rm s3://mf-assets/site/ --recursive >/dev/null
aws s3 sync site s3://mf-assets/site --exclude draft.html >/dev/null
