A colleague changes things by hand. Simulate it: run `bash /home/labuser/work/day-85/hand-edit.sh`. It suspends versioning on the bucket, lowers the queue's visibility timeout and uploads a file `keep.txt` that must survive.

Now use Terraform to find out what changed (`terraform plan` shows the difference between the configuration and reality) and bring the infrastructure back to what the configuration says. Do not fix it with the `aws` CLI, and do not change the configuration to match the manual edit: the configuration is the truth.

The check requires the mock to match the configuration again, `keep.txt` to be still in the bucket, and Terraform's state to have been written after the manual change.
