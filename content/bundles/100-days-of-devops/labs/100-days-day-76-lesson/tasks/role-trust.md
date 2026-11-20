Create the role `app-role` for EC2 instances. Its trust policy (who may assume the role) must allow only the service `ec2.amazonaws.com` to call `sts:AssumeRole`.

Give the role a permissions policy (inline or managed) that lets it read every object in the bucket `data-lake` (`s3:GetObject`) except objects under the prefix `private/`, which must be protected by an explicit `Deny` statement. It must not be able to write.
