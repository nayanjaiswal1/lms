Create an internet gateway tagged `Name=mf-igw` and attach it to the VPC `mf-vpc`. Create a route table tagged `Name=public-rt` in the VPC with a default route (`0.0.0.0/0`) to that gateway, and associate it with the two public subnets only.

The private subnets must have no route to any internet gateway (they keep using the VPC's main route table).
