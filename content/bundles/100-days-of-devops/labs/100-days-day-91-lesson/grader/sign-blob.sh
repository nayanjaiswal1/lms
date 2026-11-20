D=/home/labuser/work/day-91
A="$D/release/app-1.0.tar.gz"; SIG="$A.sig"; PUB="$D/keys/cosign.pub"
[ -s "$PUB" ] || { echo "keys/cosign.pub not found: generate a key pair in keys/"; exit 1; }
[ -s "$SIG" ] || { echo "release/app-1.0.tar.gz.sig not found"; exit 1; }
cmp -s "$A" "$D/.orig/app-1.0.tar.gz" || { echo "the release artifact was changed: sign the original"; exit 1; }
cosign verify-blob --key "$PUB" --signature "$SIG" --insecure-ignore-tlog "$A" >/dev/null 2>&1 || { echo "the signature does not verify against keys/cosign.pub"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cp "$A" "$T/x.tar.gz"; printf 'x' >> "$T/x.tar.gz"
cosign verify-blob --key "$PUB" --signature "$SIG" --insecure-ignore-tlog "$T/x.tar.gz" >/dev/null 2>&1 && { echo "a modified artifact still verifies: this is not a real signature"; exit 1; }
grep -q 'ENCRYPTED SIGSTORE PRIVATE KEY' "$D/keys/cosign.key" 2>/dev/null || { echo "keys/cosign.key (the private key) is missing"; exit 1; }
[ -z "$(find "$D/keys/cosign.key" -perm /077)" ] || { echo "the private key must be readable by you only (chmod 600)"; exit 1; }
[ ! -e "$D/release/cosign.key" ] || { echo "never publish the private key next to the release"; exit 1; }
exit 0
