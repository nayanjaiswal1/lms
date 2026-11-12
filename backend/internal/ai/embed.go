package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// embedHTTPTimeout is short on purpose: embeddings only refine a duplicate check that has a trigram
// fallback, so a slow upstream must not hold a tool call.
const embedHTTPTimeout = 3 * time.Second

// Embedder turns texts into vectors, one per text, in order.
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

// openAIEmbedder calls an OpenAI-compatible POST {baseURL}/embeddings.
type openAIEmbedder struct {
	baseURL, apiKey, model string
	dims                   int
	client                 *http.Client
}

// NewEmbedder returns nil (embeddings disabled) unless both baseURL and model are set. dims > 0 asks the
// endpoint for that vector size; 0 keeps the model's own.
func NewEmbedder(baseURL, apiKey, model string, dims int) Embedder {
	if baseURL == "" || model == "" {
		return nil
	}
	return &openAIEmbedder{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, model: model, dims: dims,
		client: &http.Client{Timeout: embedHTTPTimeout}}
}

type embedRequest struct {
	Model      string   `json:"model"`
	Input      []string `json:"input"`
	Dimensions int      `json:"dimensions,omitempty"`
}

type embedResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// embedMaxInputs is the most texts sent in one request; 100 is the smallest batch limit among the
// OpenAI-compatible endpoints in use (Gemini's).
const embedMaxInputs = 100

// Embed returns one vector per text, sending them in requests of up to embedMaxInputs.
func (e *openAIEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, 0, len(texts))
	for len(texts) > 0 {
		n := min(len(texts), embedMaxInputs)
		vecs, err := e.embedBatch(ctx, texts[:n])
		if err != nil {
			return nil, err
		}
		out, texts = append(out, vecs...), texts[n:]
	}
	return out, nil
}

func (e *openAIEmbedder) embedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	raw, err := json.Marshal(embedRequest{Model: e.model, Input: texts, Dimensions: e.dims})
	if err != nil {
		return nil, fmt.Errorf("ai: embed marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/embeddings", bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("ai: embed build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if e.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.apiKey)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ai: embed request: %w", err)
	}
	defer resp.Body.Close()
	var er embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&er); err != nil {
		return nil, fmt.Errorf("ai: embed parse response (status %d): %w", resp.StatusCode, err)
	}
	if er.Error != nil {
		return nil, fmt.Errorf("ai: embed api error (status %d): %s", resp.StatusCode, er.Error.Message)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ai: embed: unexpected status %d", resp.StatusCode)
	}
	out := make([][]float32, len(texts))
	for _, d := range er.Data {
		if d.Index < 0 || d.Index >= len(out) || len(d.Embedding) == 0 || (e.dims > 0 && len(d.Embedding) != e.dims) {
			return nil, fmt.Errorf("ai: embed: bad vector at index %d (len %d)", d.Index, len(d.Embedding))
		}
		out[d.Index] = d.Embedding
	}
	for i, v := range out {
		if v == nil {
			return nil, fmt.Errorf("ai: embed: no vector returned for input %d", i)
		}
	}
	return out, nil
}
