---
kind: lesson
stable_key: advanced-python-interview/integrations/s3-batch-uploads-sanitization
course: advanced-python-interview
section: integrations
section_title: Integrations
section_position: 14
section_group: Advanced
title: S3 Batch Uploads & Input Sanitization
position: 2
estimated_minutes: 25
source:
  - boto3.amazonaws.com
  - owasp.org
---

One presigned URL uploads exactly one object. S3 has no "upload 20 files in one request", so a batch is a **plan** request followed by many independent uploads and one **confirm** request. The client is untrusted throughout, so every name, type and size it sends must be validated or replaced on the server.

## The batch flow

1. `POST /uploads/plan` with `[{name, size, content_type}, ...]`. The API checks the count, sizes and types, authorizes once, and returns one signed POST per file.
2. The browser uploads each file straight to S3, a few at a time (3 to 5 in parallel), with per-file progress and per-file retry.
3. `POST /uploads/confirm` with the keys. The API checks each object really exists and is what it claims, then records it in the database.

Step 1 on the server:

```python
import os
import uuid
import boto3
from botocore.config import Config
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")

MAX_FILES = 20
MAX_BYTES = 10 * 1024 * 1024
ALLOWED = {"application/pdf": ".pdf"}


def plan_uploads(s3, bucket, user_id, files):
    """files: [{"name", "size", "content_type"}]. One request in, one signed POST per file out."""
    if not 1 <= len(files) <= MAX_FILES:
        raise ValueError(f"send 1-{MAX_FILES} files")
    plans = []
    for f in files:
        if f["content_type"] not in ALLOWED:
            raise ValueError(f"{f['name']}: type not allowed")
        if not 1 <= f["size"] <= MAX_BYTES:
            raise ValueError(f"{f['name']}: size out of range")
        key = f"uploads/{user_id}/{uuid.uuid4()}{ALLOWED[f['content_type']]}"   # server-generated
        post = s3.generate_presigned_post(
            bucket, key,
            Fields={"Content-Type": f["content_type"]},
            Conditions=[{"Content-Type": f["content_type"]}, ["content-length-range", 1, MAX_BYTES]],
            ExpiresIn=300,
        )
        plans.append({"name": f["name"], "key": key, **post})
    return plans


with mock_aws():
    s3 = boto3.client("s3", config=Config(signature_version="s3v4"))
    files = [{"name": f"doc{i}.pdf", "size": 1000 * (i + 1), "content_type": "application/pdf"} for i in range(12)]
    plans = plan_uploads(s3, "demo", "u42", files)
    print(len(plans), plans[0]["key"].startswith("uploads/u42/"), plans[0]["key"].endswith(".pdf"))
    print(len({p["key"] for p in plans}), sorted(plans[0]["fields"])[:3])
    for bad in ([], files * 2, [{"name": "x.exe", "size": 5, "content_type": "application/x-msdownload"}]):
        try:
            plan_uploads(s3, "demo", "u42", bad)
        except ValueError as e:
            print("rejected:", e)
```
```text
12 True True
12 ['Content-Type', 'key', 'policy']
rejected: send 1-20 files
rejected: send 1-20 files
rejected: x.exe: type not allowed
```

- Validation runs **before** anything is signed, and the whole batch is rejected on a bad request (an empty list, 24 files, or a disallowed type). Rule 3 of the project: validate at the boundary, before calling the external service.
- Keys are generated on the server: `uploads/<user>/<uuid>.pdf`. They are unique, unguessable, and contain no client text, so two users uploading `cv.pdf` can never overwrite each other and nobody can write outside their own prefix.
- The signed policy pins `Content-Type` and `content-length-range`. S3 itself refuses a file of another type or over 10 MiB, even if the client lies in step 1 or modifies the form.
- Signing 20 URLs is local CPU work (microseconds), so one plan request is cheap.

## Sanitize every client-controlled string

The original filename is useful for display and download, never for the key or a filesystem path. Keep it as metadata in your database, after cleaning it:

```python
import re
import unicodedata
from pathlib import PurePosixPath, PureWindowsPath

MAX_NAME = 100


def safe_filename(raw: str) -> str:
    """Display name only. It is never used as the S3 key."""
    name = PureWindowsPath(PurePosixPath(raw).name).name      # drop any directory part, / or \
    name = unicodedata.normalize("NFKC", name)
    name = re.sub(r"[^\w.\- ]", "_", name)                    # keep letters, digits, _ . - space
    name = re.sub(r"\s+", " ", name).strip(" .")              # no leading/trailing dots or spaces
    stem, dot, ext = name.rpartition(".")
    if not dot:
        stem, ext = name, ""
    return (stem[: MAX_NAME] or "file") + (f".{ext.lower()}" if ext else "")


for raw in ["../../etc/passwd", r"C:\Users\a\cv.PDF", "report\u202Efdp.exe", "  .hidden. ", "a/b/inv oice (1).pdf", ""]:
    print(repr(raw), "->", repr(safe_filename(raw)))
```
```text
'../../etc/passwd' -> 'passwd'
'C:\\Users\\a\\cv.PDF' -> 'cv.pdf'
'report\u202efdp.exe' -> 'report_fdp.exe'
'  .hidden. ' -> 'hidden'
'a/b/inv oice (1).pdf' -> 'inv oice _1_.pdf'
'' -> 'file'
```

What each step defeats:

- **Path traversal** (`../../etc/passwd`, `C:\Users\a\cv.PDF`): keep only the last path component, treating both `/` and `\` as separators.
- **Unicode tricks**: `\u202e` is the right-to-left override. It makes `report` + `fdp.exe` *display* as `reportexe.pdf`. `NFKC` normalization plus an allow-list (`\w`, dot, dash, space) replaces it and any control character.
- **Hidden files and odd edges**: strip leading and trailing dots and spaces; fall back to `file` for empty names; cap the length.
- **Do not trust the extension either.** The extension is only a hint. It tells nothing about the bytes.

An allow-list (keep what is known safe) is always safer than a block-list (remove known-bad characters), because you cannot enumerate every bad character.

## Confirm: never trust "I uploaded it"

A client can skip step 2, upload something else, or send a different `Content-Type`. The confirm step checks the stored object itself:

```python
import os
import boto3
from botocore.exceptions import ClientError
from moto import mock_aws

os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test", AWS_DEFAULT_REGION="us-east-1")


def confirm(s3, bucket, keys):
    """Verify each uploaded object. Independent results: one bad file never blocks the others."""
    results = {}
    for key in keys:
        try:
            head = s3.head_object(Bucket=bucket, Key=key)
            first = s3.get_object(Bucket=bucket, Key=key, Range="bytes=0-4")["Body"].read()
        except ClientError as e:
            results[key] = "missing" if e.response["Error"]["Code"] in ("404", "NoSuchKey") else "error"
            continue
        if head["ContentType"] != "application/pdf" or first != b"%PDF-":
            results[key] = "not a pdf"
        else:
            results[key] = "ok"
    return results


with mock_aws():
    s3 = boto3.client("s3")
    s3.create_bucket(Bucket="demo")
    s3.put_object(Bucket="demo", Key="good", Body=b"%PDF-1.7 ...", ContentType="application/pdf")
    s3.put_object(Bucket="demo", Key="liar", Body=b"MZ\x90\x00 exe", ContentType="application/pdf")
    print(confirm(s3, "demo", ["good", "liar", "never-uploaded"]))

    url = s3.generate_presigned_url(
        "get_object",
        Params={"Bucket": "demo", "Key": "good", "ResponseContentDisposition": 'attachment; filename="cv.pdf"',
                "ResponseContentType": "application/pdf"},
        ExpiresIn=60,
    )
    print("response-content-disposition" in url, "response-content-type" in url)
```
```text
{'good': 'ok', 'liar': 'not a pdf', 'never-uploaded': 'missing'}
True True
```

- `head_object` gives the real size and content type. A ranged `get_object` reads only the first five bytes, enough to check the PDF magic number `%PDF-` without downloading the file. The `liar` object claimed `application/pdf` but starts with `MZ`, the header of a Windows executable.
- Results are **per key**. One bad or missing file does not fail the batch: save the `ok` ones, return the rest so the user can retry them. S3 has no cross-object transaction, so all-or-nothing is not on offer for the uploads themselves. The database write that records the confirmed files, however, is one transaction.
- Magic bytes catch honest mistakes and lazy attacks, not a crafted file. For untrusted documents that other people will open, scan with an antivirus service (for example ClamAV in a worker triggered by an S3 event notification) and mark the file `pending` until it passes.

## Serving files back safely

Uploaded files are untrusted content. The last two lines of the output show the defence: presign the download with `ResponseContentDisposition='attachment; filename="cv.pdf"'` and a fixed `ResponseContentType`. The browser then downloads the file instead of rendering it, so an uploaded HTML or SVG cannot run script on your domain. Put user content in its own bucket with no public access, and serve it through presigned URLs only; if you must use a CDN domain, use a different registrable domain from your app.

## Checklist

- Count, size and type limits enforced in the plan step and again by the signed policy.
- Keys generated server-side; the original name stored as sanitized metadata.
- Short `ExpiresIn`, authorization before signing.
- Confirm step verifies existence, size, type and magic bytes per file.
- Lifecycle rule to expire unconfirmed objects under the upload prefix.
- Downloads: `attachment` disposition, private bucket, presigned URLs.

```knowledge-check
{
  "questions": [
    {
      "id": "s3-q9",
      "type": "mcq",
      "prompt": "A user must upload 20 PDFs. Which design matches how S3 works?",
      "options": [
        {
          "id": "a",
          "text": "One presigned URL that accepts 20 files"
        },
        {
          "id": "b",
          "text": "One plan request returning 20 signed POSTs, independent uploads, then one confirm request"
        },
        {
          "id": "c",
          "text": "Upload a zip through the API and unzip it on the server only"
        },
        {
          "id": "d",
          "text": "Make the bucket public so any number of files can be sent"
        }
      ],
      "correct": "b",
      "explanation": "A presigned URL or POST authorises a single object. The batch is a plan request, independent uploads, and a confirm request."
    },
    {
      "id": "s3-q10",
      "type": "mcq",
      "prompt": "Why generate the S3 key on the server instead of using the uploaded filename?",
      "options": [
        {
          "id": "a",
          "text": "Shorter keys are cheaper"
        },
        {
          "id": "b",
          "text": "A client-supplied name can collide with or overwrite other users' files and may contain traversal or control characters"
        },
        {
          "id": "c",
          "text": "S3 rejects non-ASCII keys"
        },
        {
          "id": "d",
          "text": "Filenames are always unique"
        }
      ],
      "correct": "b",
      "explanation": "A server-generated key (user prefix plus uuid) is unique and contains no client text. The original name is kept as sanitized metadata."
    },
    {
      "id": "s3-q11",
      "type": "mcq",
      "prompt": "What does `safe_filename('../../etc/passwd')` return in the lesson's implementation?",
      "options": [
        {
          "id": "a",
          "text": "'../../etc/passwd'"
        },
        {
          "id": "b",
          "text": "'passwd'"
        },
        {
          "id": "c",
          "text": "'etc_passwd'"
        },
        {
          "id": "d",
          "text": "'file'"
        }
      ],
      "correct": "b",
      "explanation": "Only the last path component is kept, then it is cleaned and lower-cased on the extension. Directory parts are dropped."
    },
    {
      "id": "s3-q12",
      "type": "mcq",
      "prompt": "An uploaded object has `ContentType: application/pdf` but its first bytes are `MZ`. What should the confirm step do?",
      "options": [
        {
          "id": "a",
          "text": "Accept it, the content type says PDF"
        },
        {
          "id": "b",
          "text": "Reject it: the stored bytes do not match the claim; check magic bytes, not just headers"
        },
        {
          "id": "c",
          "text": "Rename the extension to .exe"
        },
        {
          "id": "d",
          "text": "Retry the upload automatically"
        }
      ],
      "correct": "b",
      "explanation": "Content-Type is chosen by the uploader. Reading the first bytes (%PDF-) verifies the file without downloading all of it."
    },
    {
      "id": "s3-q13",
      "type": "mcq",
      "prompt": "Why serve user uploads with `ResponseContentDisposition: attachment`?",
      "options": [
        {
          "id": "a",
          "text": "It compresses the file"
        },
        {
          "id": "b",
          "text": "The browser downloads instead of rendering, so uploaded HTML or SVG cannot run script on your origin"
        },
        {
          "id": "c",
          "text": "It makes the URL permanent"
        },
        {
          "id": "d",
          "text": "It skips authorization"
        }
      ],
      "correct": "b",
      "explanation": "Rendering untrusted HTML or SVG inline from your origin enables XSS. attachment forces a download."
    }
  ]
}
```
