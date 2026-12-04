package captures

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/nayanjaiswal1/kit/llm"
	"github.com/nayanjaiswal1/kit/storage"
)

type JobPayload struct {
	CaptureID string `json:"capture_id"`
	UserID    string `json:"user_id"`
}

type Processor struct {
	repo    *Repo
	journal *entries.Repo
	storage storage.StorageClient
	ai      llm.LLMProvider
	cfg     *config.Config
}

func NewProcessor(pool *pgxpool.Pool, storageClient storage.StorageClient, aiProvider llm.LLMProvider, cfg *config.Config) *Processor {
	return &Processor{
		repo:    NewRepo(pool),
		journal: entries.NewRepo(pool),
		storage: storageClient,
		ai:      aiProvider,
		cfg:     cfg,
	}
}

func (pr *Processor) Process(ctx context.Context, captureID, userID string) error {
	cp, err := pr.repo.GetCaptureByID(ctx, captureID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			slog.InfoContext(ctx, "captures.Process: capture not found, skipping", "capture_id", captureID)
			return nil
		}
		return fmt.Errorf("captures.Process: fetch capture %s: %w", captureID, err)
	}
	if cp.UserID != userID {
		return fmt.Errorf("captures.Process: user_id mismatch, refusing to process (capture %s)", captureID)
	}

	claimed, err := pr.repo.MarkProcessing(ctx, captureID)
	if err != nil {
		return fmt.Errorf("captures.Process: mark processing (capture %s): %w", captureID, err)
	}
	if !claimed {
		slog.InfoContext(ctx, "captures.Process: already claimed by another run, skipping", "capture_id", captureID)
		return nil
	}

	if err := privacy.RequireAIConsent(ctx, pr.repo.pool, userID); err != nil {
		if !errors.Is(err, privacy.ErrAIConsentRequired) {
			return fmt.Errorf("captures.Process: consent check (capture %s): %w", captureID, err)
		}
		if markErr := pr.repo.MarkFailed(ctx, captureID, aiConsentMessage); markErr != nil {
			return fmt.Errorf("captures.Process: mark failed (capture %s): %w", captureID, markErr)
		}
		return nil
	}

	extractedText, image, err := pr.extract(ctx, cp)
	if err != nil {
		if markErr := pr.repo.MarkFailed(ctx, captureID, err.Error()); markErr != nil {
			return fmt.Errorf("captures.Process: mark failed (capture %s): %w", captureID, markErr)
		}
		return nil
	}

	if !pr.ai.Available() {
		if markErr := pr.repo.MarkFailed(ctx, captureID, "AI provider not available"); markErr != nil {
			return fmt.Errorf("captures.Process: mark failed (capture %s): %w", captureID, markErr)
		}
		return nil
	}

	categories, err := pr.journal.ListCategories(ctx, userID)
	if err != nil {
		return fmt.Errorf("captures.Process: list categories (capture %s): %w", captureID, err)
	}

	llmCtx, cancel := context.WithTimeout(ctx, pr.cfg.LLMTimeout)
	defer cancel()

	resp, err := pr.ai.Complete(llmCtx, llm.CompletionRequest{
		Feature:      "captures.Process",
		SystemPrompt: ai.CaptureStructureSystemPrompt,
		UserPrompt:   buildCaptureUserPrompt(extractedText, categories),
		Image:        image,
		MaxTokens:    4096,
		Temperature:  0.3,
		JSONMode:     true,
	})
	if err != nil {
		reason := "AI structuring failed. You can retry from the inbox."
		if markErr := pr.repo.MarkFailed(ctx, captureID, reason); markErr != nil {
			return fmt.Errorf("captures.Process: mark failed (capture %s): %w", captureID, markErr)
		}
		return fmt.Errorf("captures.Process: AI call (capture %s): %w", captureID, err)
	}

	var parsed StructuredSuggestion
	if err := json.Unmarshal([]byte(resp.Content), &parsed); err != nil {
		if markErr := pr.repo.MarkFailed(ctx, captureID, "Could not parse the AI response. You can retry from the inbox."); markErr != nil {
			return fmt.Errorf("captures.Process: mark failed (capture %s): %w", captureID, markErr)
		}
		return fmt.Errorf("captures.Process: parse AI response (capture %s): %w", captureID, err)
	}

	parsed.Kind = strings.TrimSpace(parsed.Kind)
	if parsed.Kind != KindQuestion {
		parsed.Kind = KindNote
	}
	parsed.Category = entries.ClampField(parsed.Category, entries.MaxCategoryLength)
	parsed.Subcategory = entries.ClampField(parsed.Subcategory, entries.MaxCategoryLength)
	parsed.Title = entries.ClampField(parsed.Title, entries.MaxTitleLength)
	parsed.Content = entries.ClampField(parsed.Content, 20000)
	if parsed.Title == "" || parsed.Content == "" {
		if markErr := pr.repo.MarkFailed(ctx, captureID, "AI response missing title/content. You can retry from the inbox."); markErr != nil {
			return fmt.Errorf("captures.Process: mark failed (capture %s): %w", captureID, markErr)
		}
		return fmt.Errorf("captures.Process: AI structure response missing required fields (capture %s)", captureID)
	}
	if parsed.Kind == KindNote && (parsed.Category == "" || parsed.Subcategory == "") {
		parsed.Category = "Captures"
		parsed.Subcategory = "Uncategorized"
	}

	if err := pr.repo.MarkReady(ctx, captureID, extractedText, parsed); err != nil {
		return fmt.Errorf("captures.Process: mark ready (capture %s): %w", captureID, err)
	}

	slog.InfoContext(ctx, "captures.Process: capture structured", "capture_id", captureID, "kind", parsed.Kind, "model", resp.Model)
	return nil
}

func (pr *Processor) extract(ctx context.Context, cp Capture) (string, *llm.ImageInput, error) {
	switch cp.Type {
	case TypeImage:
		if cp.StorageKey == nil {
			return "", nil, fmt.Errorf("captures: image capture missing storage key")
		}
		data, err := pr.storage.Download(ctx, *cp.StorageKey)
		if err != nil {
			return "", nil, fmt.Errorf("captures: download image: %w", err)
		}
		mediaType := http.DetectContentType(data)
		if !strings.HasPrefix(mediaType, "image/") {
			return "", nil, fmt.Errorf("captures: stored object is not an image (%s)", mediaType)
		}
		return "", &llm.ImageInput{Base64: base64.StdEncoding.EncodeToString(data), MediaType: mediaType}, nil

	case TypePDF:
		if cp.StorageKey == nil {
			return "", nil, fmt.Errorf("captures: pdf capture missing storage key")
		}
		data, err := pr.storage.Download(ctx, *cp.StorageKey)
		if err != nil {
			return "", nil, fmt.Errorf("captures: download pdf: %w", err)
		}
		text, err := ExtractPDFText(ctx, data)
		if err != nil {
			return "", nil, fmt.Errorf("captures.extract: %w", err)
		}
		return text, nil, nil

	case TypeLink:
		if cp.SourceURL == nil {
			return "", nil, fmt.Errorf("captures: link capture missing source url")
		}
		_, text, err := FetchLinkText(ctx, *cp.SourceURL)
		if err != nil {
			return "", nil, fmt.Errorf("captures.extract: %w", err)
		}
		return text, nil, nil

	case TypeHTML:

		if cp.ExtractedText == nil || *cp.ExtractedText == "" {
			return "", nil, fmt.Errorf("captures: html capture missing extracted text")
		}
		return *cp.ExtractedText, nil, nil

	default:
		return "", nil, fmt.Errorf("captures: unknown capture type %q", cp.Type)
	}
}

func buildCaptureUserPrompt(extractedText string, categories []entries.CategoryNode) string {
	var sb strings.Builder
	if len(categories) > 0 {
		sb.WriteString("Existing category / subcategory pairs:\n")
		entries.WriteCategoryPairs(&sb, categories)
		sb.WriteString("\n")
	}
	if extractedText != "" {
		sb.WriteString("Extracted text:\n")
		sb.WriteString(extractedText)
	} else {
		sb.WriteString("(An image is attached — read it directly.)")
	}
	return sb.String()
}
