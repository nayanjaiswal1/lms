Create a VPC with the CIDR block `10.20.0.0/16` and the tag `Name=mf-vpc`. Inside it create four /24 subnets in two availability zones, each tagged with its `Name`:

| Name | CIDR | Zone |
|---|---|---|
| public-a | 10.20.0.0/24 | us-east-1a |
| public-b | 10.20.1.0/24 | us-east-1b |
| private-a | 10.20.10.0/24 | us-east-1a |
| private-b | 10.20.11.0/24 | us-east-1b |

The two public subnets must also auto-assign public IPs to instances launched in them (`MapPublicIpOnLaunch`).
