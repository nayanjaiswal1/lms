package labbundle

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/nayanjaiswal1/kit/storage"
)

const KeyPrefix = "lab-bundles/"

func Key(sha string) string { return KeyPrefix + sha + ".tar.gz" }

func Put(ctx context.Context, store storage.PrivateStore, data []byte) (key, sha string, err error) {
	sum := sha256.Sum256(data)
	sha = hex.EncodeToString(sum[:])
	key = Key(sha)
	if err := store.Upload(ctx, key, "application/gzip", bytes.NewReader(data), int64(len(data))); err != nil {
		return "", "", fmt.Errorf("labbundle.Put: %w", err)
	}
	return key, sha, nil
}
