---
kind: lesson
id_key: advanced-python-interview/integrations/s3-boto3-basics
course: advanced-python-interview
section: integrations
section_title: "Integrations"
section_position: 14
section_group: Advanced
title: "S3 with `boto3`: Objects, Listing, Errors & Presigned URLs"
position: 0
estimated_minutes: 20
source: ["boto3.amazonaws.com", "docs.min.io"]
---
Almost every backend ends up storing files (uploads, reports, exports) in S3 or an S3-compatible store. This lesson is the integration guide: how to talk to S3 from Python with `boto3`, what the common calls return, how to handle errors, and how to let browsers upload and download directly with presigned URLs.

`boto3` is third-party (`pip install boto3`). The examples run offline against `moto`'s in-memory S3 (`pip install "moto[s3]"`), so the outputs are exact and you can try them with no AWS account. Fake `test` credentials are set in code only because `moto` needs some; in real code credentials come from the environment, an IAM role or a profile, never from source files.

## Client setup

`boto3.client("s3")` resolves credentials and region itself, in this order: explicit arguments, environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_DEFAULT_REGION`), shared config files, then the instance or task role. On AWS, prefer the role and pass nothing. Create the client **once** per process: it is thread-safe and builds its connection pool on first use.

## Put, get and list

```python
import os
import boto3
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")

with mock_aws():
    s3 = boto3.client("s3")
    s3.create_bucket(Bucket="demo")
    s3.put_object(Bucket="demo", Key="reports/a.txt", Body=b"hello", ContentType="text/plain")
    s3.put_object(Bucket="demo", Key="reports/b.txt", Body=b"world!")
    s3.put_object(Bucket="demo", Key="other/c.txt", Body=b"x")

    body = s3.get_object(Bucket="demo", Key="reports/a.txt")["Body"].read()
    print(body)

    resp = s3.list_objects_v2(Bucket="demo", Prefix="reports/")
    print([(o["Key"], o["Size"]) for o in resp["Contents"]])

    resp = s3.list_objects_v2(Bucket="demo", Delimiter="/")
    print([p["Prefix"] for p in resp["CommonPrefixes"]])
```
```text
b'hello'
[('reports/a.txt', 5), ('reports/b.txt', 6)]
['other/', 'reports/']
```

- S3 has no folders. A key such as `reports/a.txt` is one flat string; `Prefix` filters by that string and `Delimiter="/"` groups keys into `CommonPrefixes`, which is how a "directory listing" is faked.
- `get_object` returns a streaming `Body`. `.read()` loads everything into memory, so for large objects iterate `Body.iter_chunks()` or use `download_fileobj`.
- `list_objects_v2` returns at most **1000 keys per call**. For more, loop on `NextContinuationToken` or use `s3.get_paginator("list_objects_v2")`. Forgetting this is the classic "my bucket only shows 1000 files" bug.

## Errors: `ClientError` and its code

Every service error is a `botocore.exceptions.ClientError`. Branch on `e.response["Error"]["Code"]`, never on the message text:

```python
import os
import boto3
from botocore.exceptions import ClientError
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")


def exists(s3, bucket, key):
    try:
        s3.head_object(Bucket=bucket, Key=key)
        return True
    except ClientError as e:
        if e.response["Error"]["Code"] in ("404", "NoSuchKey", "NotFound"):
            return False
        raise


with mock_aws():
    s3 = boto3.client("s3")
    s3.create_bucket(Bucket="demo")
    s3.put_object(Bucket="demo", Key="k", Body=b"1")
    print(exists(s3, "demo", "k"), exists(s3, "demo", "missing"))

    try:
        s3.get_object(Bucket="demo", Key="missing")
    except ClientError as e:
        print(e.response["Error"]["Code"], e.response["ResponseMetadata"]["HTTPStatusCode"])

    try:
        s3.head_object(Bucket="no-such-bucket", Key="k")
    except ClientError as e:
        print(e.response["Error"]["Code"])
```
```text
True False
NoSuchKey 404
NoSuchBucket
```

`head_object` is the cheap existence check, but it has no response body, so a missing key comes back as the code `"404"` rather than `NoSuchKey`. Accept both, and re-raise everything else (permissions, throttling, a missing bucket must not be reported as "does not exist").

## Presigned URLs: let the client talk to S3

Streaming every upload through your API wastes bandwidth and worker time. Instead the API signs a short-lived URL and the browser transfers the bytes straight to S3:

```python
import os
from urllib.parse import urlparse, parse_qs
import boto3
from botocore.config import Config
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")

with mock_aws():
    s3 = boto3.client("s3", config=Config(signature_version="s3v4"))
    url = s3.generate_presigned_url(
        "get_object",
        Params={"Bucket": "demo", "Key": "reports/a.txt"},
        ExpiresIn=300,
    )
    u = urlparse(url)
    q = parse_qs(u.query)
    print(u.netloc, u.path)
    print(q["X-Amz-Expires"], sorted(k for k in q if k != "X-Amz-Expires"))

    post = s3.generate_presigned_post(
        "demo", "uploads/${filename}",
        Conditions=[["content-length-range", 1, 5_000_000]],
        ExpiresIn=300,
    )
    print(post["url"], sorted(post["fields"]))
```
```text
demo.s3.amazonaws.com /reports/a.txt
['300'] ['X-Amz-Algorithm', 'X-Amz-Credential', 'X-Amz-Date', 'X-Amz-Signature', 'X-Amz-SignedHeaders']
https://demo.s3.amazonaws.com/ ['key', 'policy', 'x-amz-algorithm', 'x-amz-credential', 'x-amz-date', 'x-amz-signature']
```

- Force `signature_version="s3v4"` (as above). It is the only scheme that works in newer regions and the one that carries `X-Amz-Expires`.
- A presigned GET/PUT URL is a bearer token: anyone holding it can use it until it expires. Keep `ExpiresIn` short (minutes) and generate it **after** your own authorization check.
- `generate_presigned_post` returns a URL plus form fields and a signed `policy`. Use it for uploads: the `content-length-range` condition makes S3 reject oversize files, which a plain presigned PUT cannot enforce.
- Signing is local (no network call), so it is fast, but it uses your credentials: a URL signed with temporary role credentials stops working when those credentials expire, even if `ExpiresIn` has not.

```knowledge-check
{
  "questions": [
    {
      "id": "s3-q1",
      "type": "mcq",
      "prompt": "Why does `list_objects_v2(Bucket=b)` appear to show only 1000 objects in a large bucket?",
      "options": [
        {
          "id": "a",
          "text": "The bucket is capped at 1000 objects"
        },
        {
          "id": "b",
          "text": "Each call returns at most 1000 keys; you must paginate with the continuation token or a paginator"
        },
        {
          "id": "c",
          "text": "It only lists the newest keys"
        },
        {
          "id": "d",
          "text": "Presigned URLs limit it"
        }
      ],
      "correct": "b",
      "explanation": "S3 lists at most 1000 keys per response. Use get_paginator('list_objects_v2') or loop on NextContinuationToken."
    },
    {
      "id": "s3-q2",
      "type": "mcq",
      "prompt": "A missing object makes `get_object` raise `ClientError`. How should you detect it?",
      "options": [
        {
          "id": "a",
          "text": "Compare str(e) with 'not found'"
        },
        {
          "id": "b",
          "text": "Check e.response['Error']['Code'] (NoSuchKey; '404' for head_object) and re-raise other codes"
        },
        {
          "id": "c",
          "text": "Catch Exception and return None"
        },
        {
          "id": "d",
          "text": "Check e.errno"
        }
      ],
      "correct": "b",
      "explanation": "Codes are the stable contract. Swallowing every error would hide permission and throttling problems as 'missing'."
    },
    {
      "id": "s3-q3",
      "type": "mcq",
      "prompt": "Why prefer a presigned POST over a presigned PUT for user uploads?",
      "options": [
        {
          "id": "a",
          "text": "It is faster"
        },
        {
          "id": "b",
          "text": "Its signed policy can enforce conditions such as content-length-range, so S3 rejects oversize files"
        },
        {
          "id": "c",
          "text": "It does not expire"
        },
        {
          "id": "d",
          "text": "It needs no credentials"
        }
      ],
      "correct": "b",
      "explanation": "The policy document is signed and enforced by S3. A presigned PUT only authorises one exact request."
    },
    {
      "id": "s3-q4",
      "type": "mcq",
      "prompt": "Who should be able to use a presigned URL you hand out, and for how long?",
      "options": [
        {
          "id": "a",
          "text": "Only the authenticated user; it is tied to their session"
        },
        {
          "id": "b",
          "text": "Anyone who has the URL, until it expires, so authorise first and keep ExpiresIn short"
        },
        {
          "id": "c",
          "text": "Only the same IP address"
        },
        {
          "id": "d",
          "text": "Nobody until it is activated"
        }
      ],
      "correct": "b",
      "explanation": "A presigned URL is a bearer token. S3 checks only the signature and expiry, not who is holding it."
    }
  ]
}
```
