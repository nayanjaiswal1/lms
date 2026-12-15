# embedcache

Shared read-through cache for embeddings in `content_embeddings`, used by course recommendations and the AI
connector (`mcpconnect/related.go`, which keeps its own candidate query but uses `ContentHash` and `Cosine` here).

## embedcache.go

### `func (Cache) Vectors`

Reads the stored rows for all items in one query, embeds only those whose hash (model, dims, text) changed, in
batches of 100, and upserts them. A nil cache or nil embedder returns `ErrUnavailable` so callers can fall back
without a config check of their own. Cosine and the hash are generic maths; they live here instead of the shared
kit only because the cache is tied to this app's table.
