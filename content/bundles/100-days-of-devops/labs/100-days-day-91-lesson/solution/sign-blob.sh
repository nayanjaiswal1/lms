D=/home/labuser/work/day-91
cd "$D/keys" && rm -f cosign.key cosign.pub
COSIGN_PASSWORD="" cosign generate-key-pair >/dev/null 2>&1
COSIGN_PASSWORD="" cosign sign-blob --key "$D/keys/cosign.key" --tlog-upload=false --output-signature "$D/release/app-1.0.tar.gz.sig" "$D/release/app-1.0.tar.gz" >/dev/null 2>&1
