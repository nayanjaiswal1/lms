---
kind: quiz
id_key: 100-days/revision-16/quiz
course: 100-days-of-devops
section: revision-16
section_title: Revision & Test 16
section_position: 96
title: "Test 16: IAM, storage, networking, compute and load balancing"
position: 1
estimated_minutes: 15
source:
  - original
pass_percentage: 70
duration_minutes: 20
questions:
  - id_key: q1
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A policy allows s3:GetObject on arn:aws:s3:::reports and nothing else is attached. Reading reports/q1.csv fails. Why?"
    options:
      - text: "Object actions need the object ARN (arn:aws:s3:::reports/*); the bucket ARN names the bucket, not its objects"
        correct: true
      - text: "GetObject is not a valid action"
      - text: "Policies only work on groups"
      - text: "The bucket must be public first"
    explanation: "The bucket and its objects are different resources. Bucket-level actions such as ListBucket use the bucket ARN, object-level actions use the /* ARN."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A role trusts Principal * to sts:AssumeRole, and its permissions policy is tightly scoped. What is wrong?"
    options:
      - text: "Anyone able to call the API can assume it, so the trust policy must name only the intended service or account"
        correct: true
      - text: "Nothing, trust policies are ignored"
      - text: "The permissions policy overrides the trust policy"
      - text: "Roles cannot have permissions policies"
    explanation: "Trust decides who becomes the role. A tight permissions policy does not help when everyone may assume it."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Versioning is on and a developer deletes an object by mistake. What is the fastest correct recovery?"
    options:
      - text: "Remove the delete marker (delete that version id); the previous version becomes current again"
        correct: true
      - text: "Restore the bucket from a backup of the account"
      - text: "Nothing, the data is gone"
      - text: "Re-upload from memory"
    explanation: "On a versioned bucket a plain delete only adds a delete marker. Deleting the marker brings the earlier version back."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Instances in a subnet cannot reach the internet although the VPC has an internet gateway and the security groups allow all outbound traffic. What do you check first?"
    options:
      - text: "Whether the subnet's route table has a 0.0.0.0/0 route to the internet gateway (and the instance has a public address)"
        correct: true
      - text: "The size of the instance"
      - text: "The bucket policy"
      - text: "The tags of the VPC"
    explanation: "A subnet is public only through its route table. The gateway existing is not enough, and the instance also needs a public address."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Why reference web-sg as the source in the database security group instead of 10.20.0.0/16?"
    options:
      - text: "Only members of the web tier can connect, and the rule keeps working when instances are replaced or addresses change"
        correct: true
      - text: "Security groups cannot contain CIDR blocks"
      - text: "It makes the database faster"
      - text: "CIDR rules are denied by default"
    explanation: "A group reference is an identity, a CIDR is a location. Every host in the range could otherwise reach the database."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A scheduled job stops all instances tagged Env=dev every evening. A new instance is launched without tags. What happens, and what prevents it?"
    options:
      - text: "It keeps running and costs money; enforce required tags at launch and report untagged resources"
        correct: true
      - text: "It is stopped anyway"
      - text: "It cannot be launched"
      - text: "Tags are applied automatically from the subnet"
    explanation: "Tag-driven automation only reaches what is tagged. A tagging standard checked at creation time closes the gap."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A listener has /* at priority 20 to service A and /api/* at priority 30 to service B. Where does /api/orders go?"
    options:
      - text: "Service A, because the lowest matching priority wins; give the specific rule the smaller number"
        correct: true
      - text: "Service B, the longest path wins"
      - text: "Both, the load balancer duplicates the request"
      - text: "Neither, the request is rejected"
    explanation: "Rules are tried by ascending priority and the first match decides. Specificity is only expressed through ordering."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: a team runs a web app on two instances in one subnet with a public address each, a database on a third instance with port 5432 open to the world, one access key for all engineers stored in a shared file, and a bucket of customer exports that is readable by anyone with the link. Redesign it for production. Cover the network layout (subnets,
      zones, which are public), how traffic reaches the app, the security group rules, how identities and permissions are handled (users, groups, roles, least privilege, an explicit deny), and how the bucket is protected (policy, versioning, lifecycle). Name the services, commands or policy keys you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: a VPC with public subnets (load balancer, route to the internet gateway) and private subnets (app and database) across two zones; an ALB with target group, health check and listener rules in front of the app instances, which accept traffic only from the balancer's security group; the database group allowing 5432 only from the app group; IAM groups and roles instead of a shared key (instance role for the app, short-lived credentials, MFA for humans), least-privilege policies with exact ARNs and an explicit deny for sensitive prefixes; the bucket private with block public access, a policy requiring aws:SecureTransport, versioning for recovery and lifecycle rules for old versions and temporary exports; tags for ownership and cost. Extra credit for audit logging and rotating or removing the leaked key."
---
