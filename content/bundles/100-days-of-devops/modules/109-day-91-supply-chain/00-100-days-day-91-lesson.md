---
kind: lesson
stable_key: 100-days/day-91/lesson
course: 100-days-of-devops
section: day-91-supply-chain
section_title: 'Day 91: Supply chain security'
section_position: 109
section_group: 'Block 9: DevSecOps (days 86 to 92)'
title: 'Day 91: Sign artifacts with cosign, pin images by digest and ship an SBOM'
estimated_minutes: 50
source:
  - original
---

Most attacks on software today do not break your code; they arrive through something you trust: a dependency, a base image, a build step, a download. The **supply chain** is everything between the source and what runs in production. Three habits cover a large part of the risk: sign what you build so consumers can verify it, pin what you consume so it cannot change under you, and keep an inventory so you can answer "are we affected?" quickly.

## Signing and verifying

A digital signature is made with a private key and checked with the matching public key. `cosign` signs files ("blobs") and container images. Verifying is cheap and should be automatic: in CI before deploying, in a cluster admission policy before running an image.

```bash
COSIGN_PASSWORD="" cosign generate-key-pair
COSIGN_PASSWORD="" cosign sign-blob --key cosign.key --tlog-upload=false \
   --output-signature app.sig app.tar.gz
cosign verify-blob --key cosign.pub --signature app.sig --insecure-ignore-tlog app.tar.gz
```

Change one byte of the file and verification fails. Keep `cosign.key` private (mode 600, never in git or next to the release); distribute `cosign.pub` and publish its fingerprint somewhere independent of the download.

[[lab-task:1]]

## Pin what you consume

Tags are labels that the owner can move. Digests identify content. Use `name:tag@sha256:digest` in Dockerfiles and manifests; keep the tag for readers and let an update bot propose new digests. Pin base images in particular, because every build inherits whatever they contain.

[[lab-task:2]]

## An inventory you can search

An SBOM (SPDX and CycloneDX are the two common formats) lists packages, versions and licences. Generate it at build time from the exact thing you ship, store it with the release, sign it, and scan it again when the vulnerability database changes. Scanning an SBOM does not need the source or the image any more, only the file.

```bash
trivy fs --format cyclonedx -o sbom.cdx.json app
trivy sbom --severity HIGH,CRITICAL sbom.cdx.json
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d91-q1", "type": "mcq",
    "prompt": "An attacker replaces the release file on your download server. Customers who verify the cosign signature with your public key (obtained earlier from another source) see what?",
    "options": [
      {"id": "a", "text": "Verification fails, because the new bytes do not match the signature and the attacker does not have the private key"},
      {"id": "b", "text": "Verification still passes, the file name is the same"},
      {"id": "c", "text": "Verification passes if the file size is unchanged"},
      {"id": "d", "text": "Nothing: signatures only protect the private key"}
    ],
    "correct": "a",
    "explanation": "The signature is over the exact content. Without the private key, the attacker cannot produce a valid one for different bytes. The public key must have reached the customer through a path the attacker does not control." },
  { "id": "d91-q2", "type": "mcq",
    "prompt": "Why is FROM python:3.12-slim@sha256:... safer than FROM python:3.12-slim?",
    "options": [
      {"id": "a", "text": "The digest names exact content, so a moved or compromised tag cannot change what your build pulls"},
      {"id": "b", "text": "It makes the image smaller"},
      {"id": "c", "text": "It skips vulnerability scanning"},
      {"id": "d", "text": "It removes the need for a registry"}
    ],
    "correct": "a",
    "explanation": "A tag is a mutable pointer. A digest is a hash of the content: if the bytes differ, the digest differs and the pull is refused." }
] }
```
