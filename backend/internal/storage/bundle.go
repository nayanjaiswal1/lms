package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const BundleKeyPrefix = "lab-bundles/"

func BundleKey(sha string) string { return BundleKeyPrefix + sha + ".tar.gz" }

func PutBundle(ctx context.Context, store PrivateStore, data []byte) (key, sha string, err error) {
	sum := sha256.Sum256(data)
	sha = hex.EncodeToString(sum[:])
	key = BundleKey(sha)
	if err := store.Upload(ctx, key, "application/gzip", bytes.NewReader(data), int64(len(data))); err != nil {
		return "", "", fmt.Errorf("storage.PutBundle: %w", err)
	}
	return key, sha, nil
}
