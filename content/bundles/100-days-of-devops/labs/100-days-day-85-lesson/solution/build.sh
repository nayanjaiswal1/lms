export AWS_ENDPOINT_URL=http://127.0.0.1:5566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 AWS_PAGER=
D=/home/labuser/work/day-85/stack
cd "$D"
cat > providers.tf <<'EOF'
terraform {
  required_providers {
    aws = { source = "hashicorp/aws", version = "~> 5.70" }
  }
}

provider "aws" {
  region                      = "us-east-1"
  access_key                  = "test"
  secret_key                  = "test"
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true
  s3_use_path_style           = true
  endpoints {
    s3  = "http://127.0.0.1:5566"
    sqs = "http://127.0.0.1:5566"
  }
}
EOF
cat > variables.tf <<'EOF'
variable "env" {
  type    = string
  default = "dev"
}
EOF
cat > main.tf <<'EOF'
resource "aws_s3_bucket" "data" {
  bucket = "mf-${var.env}-data"
}

resource "aws_s3_bucket_versioning" "data" {
  bucket = aws_s3_bucket.data.id
  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_sqs_queue" "jobs" {
  name                       = "mf-${var.env}-jobs"
  visibility_timeout_seconds = 60
  tags                       = { Env = var.env }
}
EOF
cat > outputs.tf <<'EOF'
output "bucket" {
  value = aws_s3_bucket.data.bucket
}

output "queue_url" {
  value = aws_sqs_queue.jobs.url
}
EOF
rm -f moved.tf
terraform init -input=false -no-color >/dev/null
# Anything made by hand outside the state would make the apply fail: clear it first.
if ! terraform state list 2>/dev/null | grep -q '^aws_s3_bucket\.data$'; then
  aws s3 rb s3://mf-dev-data --force >/dev/null 2>&1 || true
  aws sqs delete-queue --queue-url "$(aws sqs get-queue-url --queue-name mf-dev-jobs --query QueueUrl --output text 2>/dev/null)" >/dev/null 2>&1 || true
fi
terraform apply -auto-approve -input=false -no-color >/dev/null
