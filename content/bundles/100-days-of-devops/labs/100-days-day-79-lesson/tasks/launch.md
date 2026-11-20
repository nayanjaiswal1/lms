The platform team already created a VPC with the subnet `platform-subnet` and the security group `platform-sg` (see `aws ec2 describe-subnets`). Launch one instance there:

- the AMI: the Ubuntu image with the newest name that moto offers (names start with `ubuntu/images/`; find it with `describe-images`, do not hard-code an id from a guess)
- type `t3.micro`
- subnet `platform-subnet`, security group `platform-sg`
- tags `Name=web-1` and `Env=dev`
- user data: the script you write in `/home/labuser/work/day-79/user-data.sh`. It must start with `#!/bin/bash` and write the text `web-1` to `/etc/hostname`.
