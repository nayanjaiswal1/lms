The bucket now belongs to a reusable storage component. In the same `stack` directory create the module `modules/storage` with `variables.tf`, `main.tf` and `outputs.tf`. It takes the input variable `bucket_name` and contains the bucket and its versioning resource, and outputs `bucket`.

In the root configuration replace the two resources with `module "storage"` (source `./modules/storage`, `bucket_name` built from `var.env`). The queue stays in the root. Keep the root output `bucket` working (read it from the module). Use `moved` blocks so that Terraform moves the two existing resources into the module instead of destroying them, then run `terraform init` and `terraform apply`.

The bucket holds `keep.txt`; if the bucket were recreated that object would be gone.
