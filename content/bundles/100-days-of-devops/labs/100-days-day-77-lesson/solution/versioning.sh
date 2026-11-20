export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
cd /home/labuser/work/day-77
cp .orig/app.json app.json
aws s3 mb s3://mf-assets >/dev/null 2>&1 || true
aws s3api put-bucket-versioning --bucket mf-assets --versioning-configuration Status=Enabled
aws s3 cp app.json s3://mf-assets/config/app.json >/dev/null
sed -i 's/"release": "[0-9]*"/"release": "2"/' app.json
aws s3 cp app.json s3://mf-assets/config/app.json >/dev/null
