---
kind: lesson
stable_key: advanced-python-interview/integrations/s3-uploads-testing-minio
course: advanced-python-interview
section: integrations
section_title: Integrations
section_position: 14
section_group: Advanced
title: 'S3 in Production: Large Uploads, Testing & MinIO'
position: 1
estimated_minutes: 20
source:
  - boto3.amazonaws.com
  - docs.min.io
---

The basics work on small objects. This lesson covers what changes in real services: large files, sync-vs-async, keeping the same code working across AWS, MinIO and tests, and encryption.

## Large uploads: multipart

`put_object` sends the body in one request (limit 5 GB). The managed helpers `upload_file` / `upload_fileobj` switch to **multipart upload** automatically above a threshold, split the data into parts, and upload them in parallel threads. You tune that with `TransferConfig`:

```python
import io
import os
import boto3
from boto3.s3.transfer import TransferConfig
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")

with mock_aws():
    s3 = boto3.client("s3")
    s3.create_bucket(Bucket="demo")
    cfg = TransferConfig(multipart_threshold=5 * 1024 * 1024, multipart_chunksize=5 * 1024 * 1024)
    data = io.BytesIO(b"a" * (12 * 1024 * 1024))
    s3.upload_fileobj(data, "demo", "big.bin", Config=cfg, ExtraArgs={"ContentType": "application/octet-stream"})
    head = s3.head_object(Bucket="demo", Key="big.bin")
    print(head["ContentLength"], head["ContentType"], "-" in head["ETag"])
```
```text
12582912 application/octet-stream True
```

12 MiB with 5 MiB parts becomes three parts (5 + 5 + 2). The trailing `True` shows a dash in the `ETag`: multipart ETags look like `<hash>-3`, so they are **not** the MD5 of the file. Never use an ETag as a checksum for multipart objects; request `ChecksumAlgorithm="SHA256"` if you need integrity. Every part but the last must be at least 5 MiB, and abandoned multipart uploads keep costing storage until you add a lifecycle rule to abort incomplete uploads.

## `boto3` is blocking

All `boto3` calls are synchronous. Called directly inside a coroutine they freeze the event loop exactly like `time.sleep` (see the blocking-calls lesson in Concurrency). In `asyncio` code wrap them: `await asyncio.to_thread(s3.put_object, ...)`. The client is thread-safe, so one shared client is fine. For heavy async use there is the separate `aioboto3` package, but `to_thread` is usually enough.

## One code path for AWS, MinIO and tests

The portable pattern is to put the only environment-specific value, the endpoint, in configuration and keep the calling code identical:

```python
import os
import boto3
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")


def make_client():
    """Same code path for AWS, MinIO and tests: only env vars change."""
    return boto3.client("s3", endpoint_url=os.environ.get("S3_ENDPOINT_URL") or None)


def save_report(s3, bucket, name, text):
    key = f"reports/{name}.txt"
    s3.put_object(Bucket=bucket, Key=key, Body=text.encode(), ServerSideEncryption="AES256")
    return key


with mock_aws():
    s3 = make_client()
    s3.create_bucket(Bucket="demo")
    key = save_report(s3, "demo", "q1", "ok")
    obj = s3.get_object(Bucket="demo", Key=key)
    print(key, obj["Body"].read(), obj["ServerSideEncryption"])
```
```text
reports/q1.txt b'ok' AES256
```

`endpoint_url=None` means real AWS; set `S3_ENDPOINT_URL` to point at MinIO or any S3-compatible service. `ServerSideEncryption="AES256"` asks S3 to encrypt the object at rest (S3 now encrypts new objects by default, but being explicit documents intent and matters for `aws:kms` with your own key).

<details>
<summary>MinIO: the same client against a self-hosted S3</summary>

[MinIO](https://min.io) is an S3-compatible object store you can run locally or in your cluster. It is the usual stand-in for S3 in development and a real option in production. `boto3` talks to it unchanged; three settings differ:

```python
import os
import boto3
from botocore.config import Config

s3 = boto3.client(
    "s3",
    endpoint_url="http://localhost:9000",
    aws_access_key_id=os.environ["MINIO_ROOT_USER"],
    aws_secret_access_key=os.environ["MINIO_ROOT_PASSWORD"],
    region_name="us-east-1",
    config=Config(s3={"addressing_style": "path"}, signature_version="s3v4"),
)
print(s3.meta.endpoint_url)
print(s3.generate_presigned_url("get_object", Params={"Bucket": "demo", "Key": "a.txt"}).split("?")[0])
```
```text
http://localhost:9000
http://localhost:9000/demo/a.txt
```

- `endpoint_url`: where MinIO listens (API on port `9000`, console on `9001`).
- `addressing_style="path"`: AWS uses virtual-host URLs (`demo.s3.amazonaws.com/key`), but a local hostname such as `localhost` cannot have a bucket subdomain, so MinIO needs `host/bucket/key`. Note the printed presigned URL: bucket in the path.
- Credentials: the MinIO root user/password (`MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD`), or better, a service account scoped to one bucket. Read them from environment variables like any secret.

Start one for development:

```bash
docker run -p 9000:9000 -p 9001:9001 \
  -e MINIO_ROOT_USER -e MINIO_ROOT_PASSWORD \
  minio/minio server /data --console-address ":9001"
```

Presigned URLs are signed for the **endpoint host you configured**. If your app talks to `http://minio:9000` inside Docker but the browser must reach `http://localhost:9000`, a URL signed for `minio` will fail with `SignatureDoesNotMatch` in the browser. Sign with a client whose `endpoint_url` is the public address.
</details>

## Testing without a network

The first-lesson examples all use `moto`'s `mock_aws()`: it intercepts `boto3` calls and serves an in-memory S3, so a test exercises your real code (keys, encryption flag, error handling) with no AWS account, no Docker and no cleanup. Use MinIO instead for an integration test of presigned URLs or very large objects, which an in-process fake cannot fully reproduce.

```knowledge-check
{
  "questions": [
    {
      "id": "s3-q5",
      "type": "mcq",
      "prompt": "Why must you not treat the ETag of a multipart-uploaded object as its MD5?",
      "options": [
        {
          "id": "a",
          "text": "ETags are random"
        },
        {
          "id": "b",
          "text": "Multipart ETags are a hash of part hashes with a '-<parts>' suffix, not the MD5 of the whole body"
        },
        {
          "id": "c",
          "text": "S3 does not return ETags for large objects"
        },
        {
          "id": "d",
          "text": "The ETag is the file name"
        }
      ],
      "correct": "b",
      "explanation": "For multipart objects the ETag is derived from the parts. Use an explicit checksum algorithm when you need integrity."
    },
    {
      "id": "s3-q6",
      "type": "mcq",
      "prompt": "You call `s3.put_object(...)` (boto3) directly inside an `async def` FastAPI handler. What is the problem?",
      "options": [
        {
          "id": "a",
          "text": "Nothing, boto3 is async"
        },
        {
          "id": "b",
          "text": "It is a blocking call: it stalls the event loop for every request; use asyncio.to_thread or an async client"
        },
        {
          "id": "c",
          "text": "boto3 cannot be used with threads"
        },
        {
          "id": "d",
          "text": "It raises RuntimeError"
        }
      ],
      "correct": "b",
      "explanation": "boto3 does synchronous network I/O. Offload with asyncio.to_thread (the client is thread-safe) or use aioboto3."
    },
    {
      "id": "s3-q7",
      "type": "mcq",
      "prompt": "Why does MinIO usually need `addressing_style='path'` when reached at `localhost:9000`?",
      "options": [
        {
          "id": "a",
          "text": "MinIO has no buckets"
        },
        {
          "id": "b",
          "text": "Virtual-host style needs a bucket subdomain (bucket.localhost), which a plain local hostname does not provide"
        },
        {
          "id": "c",
          "text": "It is faster"
        },
        {
          "id": "d",
          "text": "AWS requires it"
        }
      ],
      "correct": "b",
      "explanation": "Virtual-host addressing puts the bucket in the hostname. With path style the bucket is the first path segment."
    },
    {
      "id": "s3-q8",
      "type": "mcq",
      "prompt": "The app signs a presigned URL using `endpoint_url='http://minio:9000'` (Docker-internal) and the browser gets `SignatureDoesNotMatch`. Why?",
      "options": [
        {
          "id": "a",
          "text": "The URL expired instantly"
        },
        {
          "id": "b",
          "text": "The signature covers the host; the browser reaches a different host, so it must be signed for the public endpoint"
        },
        {
          "id": "c",
          "text": "MinIO does not support presigned URLs"
        },
        {
          "id": "d",
          "text": "Path style is disabled"
        }
      ],
      "correct": "b",
      "explanation": "SigV4 includes the Host header. A URL signed for one hostname is invalid when requested through another."
    }
  ]
}
```
