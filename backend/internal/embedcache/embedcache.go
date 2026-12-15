package embedcache

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/llm"
)

const batchSize = 100

var ErrUnavailable = errors.New("embedcache: no embedding provider configured")

type Item struct {
	Kind string
	ID   string
	Text string
}

type Cache struct {
	pool     *pgxpool.Pool
	embedder llm.Embedder
	model    string
	dims     int
}

func New(pool *pgxpool.Pool, embedder llm.Embedder, model string, dims int) *Cache {
	return &Cache{pool: pool, embedder: embedder, model: model, dims: dims}
}

func ContentHash(model string, dims int, text string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d\x00%s", model, dims, text))))
}

func Cosine(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot, na, nb = dot+x*y, na+x*x, nb+y*y
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / math.Sqrt(na*nb)
}

func (c *Cache) Vectors(ctx context.Context, items []Item) ([][]float32, error) {
	if c == nil || c.embedder == nil {
		return nil, ErrUnavailable
	}
	out := make([][]float32, len(items))
	if len(items) == 0 {
		return out, nil
	}
	kinds, ids := make([]string, len(items)), make([]string, len(items))
	for i, it := range items {
		kinds[i], ids[i] = it.Kind, it.ID
	}
	rows, err := c.pool.Query(ctx,
		`SELECT t.ord::int - 1, ce.content_hash, ce.embedding
		   FROM unnest($1::text[], $2::uuid[]) WITH ORDINALITY AS t(kind, id, ord)
		   JOIN content_embeddings ce ON ce.source_type = t.kind AND ce.source_id = t.id AND ce.model = $3`,
		kinds, ids, c.model)
	if err != nil {
		return nil, fmt.Errorf("embedcache: read: %w", err)
	}
	stored := make([]string, len(items))
	for rows.Next() {
		var i int
		var hash string
		var vec []float32
		if err := rows.Scan(&i, &hash, &vec); err != nil {
			rows.Close()
			return nil, fmt.Errorf("embedcache: scan: %w", err)
		}
		stored[i], out[i] = hash, vec
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("embedcache: read: %w", err)
	}

	hashes := make([]string, len(items))
	var stale []int
	for i, it := range items {
		hashes[i] = ContentHash(c.model, c.dims, it.Text)
		if out[i] == nil || stored[i] != hashes[i] {
			out[i] = nil
			stale = append(stale, i)
		}
	}
	for start := 0; start < len(stale); start += batchSize {
		chunk := stale[start:min(start+batchSize, len(stale))]
		texts := make([]string, len(chunk))
		for k, i := range chunk {
			texts[k] = items[i].Text
		}
		vecs, err := c.embedder.Embed(ctx, texts)
		if err != nil {
			return nil, fmt.Errorf("embedcache: embed: %w", err)
		}
		if len(vecs) != len(texts) {
			return nil, fmt.Errorf("embedcache: embedder returned %d vectors for %d texts", len(vecs), len(texts))
		}
		batch := &pgx.Batch{}
		for k, i := range chunk {
			out[i] = vecs[k]
			batch.Queue(`INSERT INTO content_embeddings (source_type, source_id, model, content_hash, embedding)
				VALUES ($1, $2::uuid, $3, $4, $5)
				ON CONFLICT (source_type, source_id, model) DO UPDATE
				SET content_hash = EXCLUDED.content_hash, embedding = EXCLUDED.embedding, updated_at = now()`,
				items[i].Kind, items[i].ID, c.model, hashes[i], vecs[k])
		}
		if err := c.pool.SendBatch(ctx, batch).Close(); err != nil {
			return nil, fmt.Errorf("embedcache: store: %w", err)
		}
	}
	return out, nil
}
