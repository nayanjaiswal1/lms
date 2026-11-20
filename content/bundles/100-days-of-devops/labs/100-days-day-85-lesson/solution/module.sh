export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
D=/home/labuser/work/day-85/stack
cd "$D"
mkdir -p modules/storage
rm -f modules/storage/*.tf
cat > modules/storage/variables.tf <<'EOF'
variable "bucket_name" {
  type = string
}
EOF
cat > modules/storage/main.tf <<'EOF'
resource "aws_s3_bucket" "data" {
  bucket = var.bucket_name
}

resource "aws_s3_bucket_versioning" "data" {
  bucket = aws_s3_bucket.data.id
  versioning_configuration {
    status = "Enabled"
  }
}
EOF
cat > modules/storage/outputs.tf <<'EOF'
output "bucket" {
  value = aws_s3_bucket.data.bucket
}
EOF
cat > main.tf <<'EOF'
module "storage" {
  source      = "./modules/storage"
  bucket_name = "mf-${var.env}-data"
}

resource "aws_sqs_queue" "jobs" {
  name                       = "mf-${var.env}-jobs"
  visibility_timeout_seconds = 60
  tags                       = { Env = var.env }
}

moved {
  from = aws_s3_bucket.data
  to   = module.storage.aws_s3_bucket.data
}

moved {
  from = aws_s3_bucket_versioning.data
  to   = module.storage.aws_s3_bucket_versioning.data
}
EOF
cat > outputs.tf <<'EOF'
output "bucket" {
  value = module.storage.bucket
}

output "queue_url" {
  value = aws_sqs_queue.jobs.url
}
EOF
terraform init -input=false -no-color >/dev/null
terraform apply -auto-approve -input=false -no-color >/dev/null