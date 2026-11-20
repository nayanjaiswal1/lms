`/home/labuser/work/day-91/release/app-1.0.tar.gz` is a release artifact. Generate a cosign key pair in `/home/labuser/work/day-91/keys/` (files `cosign.key` and `cosign.pub`) and sign the artifact. Write the signature to `release/app-1.0.tar.gz.sig`.

The lab has no network, so sign without uploading to a transparency log. Use an empty password in this lab by setting `COSIGN_PASSWORD=""`. The check verifies the signature with your public key, and also proves that a modified artifact would fail to verify.
