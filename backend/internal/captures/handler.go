package captures

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/storage"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	maxUploadBytes   = 20 << 20
	maxHTMLChars     = 2_000_000
	captureKeyPrefix = "captures"

	jobCapturesProcess = "captures.process"

	aiConsentMessage = "Turn on AI processing under Settings > Privacy to use captures."
)

type Handler struct {
	repo    *Repo
	journal *entries.Repo
	srs     *srs.Repo
	storage storage.StorageClient
	jobs    *jobs.Registry
	pool    *pgxpool.Pool

	quotaBytes int64
}

func NewHandler(pool *pgxpool.Pool, storageClient storage.StorageClient, jobsRegistry *jobs.Registry, quotaBytes int64) *Handler {
	return &Handler{
		quotaBytes: quotaBytes,
		repo:       NewRepo(pool),
		journal:    entries.NewRepo(pool),
		srs:        srs.NewRepo(pool),
		storage:    storageClient,
		jobs:       jobsRegistry,
		pool:       pool,
	}
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound: {Status: http.StatusNotFound, Message: "Not found."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

func (h *Handler) enqueueProcessing(r *http.Request, userID, orgID, captureID string) error {
	var orgIDPtr *string
	if orgID != "" {
		orgIDPtr = &orgID
	}
	_, err := jobs.Enqueue(r.Context(), h.pool, h.jobs, jobs.EnqueueParams{
		Handler:   jobCapturesProcess,
		Priority:  jobs.PriorityNormal,
		Payload:   JobPayload{CaptureID: captureID, UserID: userID},
		OrgID:     orgIDPtr,
		CreatedBy: &userID,
	})
	if err != nil {
		_ = h.repo.MarkFailed(r.Context(), captureID, "Failed to queue processing.")
	}
	return err
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		h.createUpload(w, r)
		return
	}
	h.createFromJSON(w, r)
}

func (h *Handler) requireAIConsent(w http.ResponseWriter, r *http.Request, userID string) bool {
	return privacy.EnforceAIConsent(w, r, h.pool, userID, aiConsentMessage)
}

func (h *Handler) createUpload(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !h.requireAIConsent(w, r, claims.UserID) {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, (maxUploadBytes+1)*int64(MaxItemsPerRequest))
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Failed to parse multipart form.")
		return
	}

	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "At least one file is required.")
		return
	}
	if len(files) > MaxItemsPerRequest {
		httputil.WriteError(w, http.StatusUnprocessableEntity, fmt.Sprintf("At most %d files per upload.", MaxItemsPerRequest))
		return
	}

	type validatedFile struct {
		data        []byte
		mime        string
		captureType string
	}
	validated := make([]validatedFile, 0, len(files))
	for _, fh := range files {
		data, mime, captureType, err := readAndValidateUpload(fh)
		if err != nil {
			httputil.WriteError(w, http.StatusUnprocessableEntity, fmt.Sprintf("%s: %s", fh.Filename, err.Error()))
			return
		}
		validated = append(validated, validatedFile{data: data, mime: mime, captureType: captureType})
	}

	var incoming int64
	for _, v := range validated {
		incoming += int64(len(v.data))
	}
	stored, err := h.repo.StoredBytes(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if stored+incoming > h.quotaBytes {
		httputil.WriteError(w, http.StatusRequestEntityTooLarge,
			fmt.Sprintf("Capture storage is full (%d MB limit). Dismiss some captures to free space.", h.quotaBytes>>20))
		return
	}

	captures := make([]Capture, 0, len(validated))
	for _, v := range validated {
		rnd := authtoken.RandomHex(16)
		key := fmt.Sprintf("%s/%s/%s%s", captureKeyPrefix, claims.UserID, rnd, extensionForMIME(v.mime))

		if _, err := h.storage.Upload(r.Context(), key, v.mime, bytes.NewReader(v.data), int64(len(v.data))); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to store one or more uploads.")
			return
		}
		capture, err := h.repo.CreateUploadCapture(r.Context(), claims.UserID, v.captureType, key, int64(len(v.data)))
		if err != nil {
			writeDomainError(w, err)
			return
		}
		if err := h.enqueueProcessing(r, claims.UserID, claims.OrgID, capture.ID); err != nil {
			capture.Status = StatusFailed
		}
		captures = append(captures, capture)
	}

	httputil.WriteJSON(w, http.StatusAccepted, captures)
}

func readAndValidateUpload(fh *multipart.FileHeader) (data []byte, mime, captureType string, err error) {
	file, err := fh.Open()
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to open upload")
	}
	defer file.Close()

	data, err = io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to read upload")
	}
	if int64(len(data)) > maxUploadBytes {
		return nil, "", "", fmt.Errorf("file must be under %d MB", maxUploadBytes>>20)
	}

	mime = http.DetectContentType(data[:min(512, len(data))])
	switch mime {
	case "image/jpeg", "image/png", "image/webp":
		captureType = TypeImage
	case "application/pdf":
		captureType = TypePDF
	default:
		return nil, "", "", fmt.Errorf("unsupported file type: %s", mime)
	}
	return data, mime, captureType, nil
}

func (h *Handler) createFromJSON(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !h.requireAIConsent(w, r, claims.UserID) {
		return
	}
	var req CreateJSONRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	total := len(req.URLs) + len(req.HTML)
	if total == 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"urls": "Provide at least one url or html item (or a multipart file upload).",
		})
		return
	}
	if total > MaxItemsPerRequest {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"urls": fmt.Sprintf("At most %d items per request.", MaxItemsPerRequest),
		})
		return
	}

	urls := make([]string, 0, len(req.URLs))
	for _, rawURL := range req.URLs {
		u := strings.TrimSpace(rawURL)
		if u == "" {
			continue
		}
		if len(u) > 2000 || (!strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://")) {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
				"urls": fmt.Sprintf("%q is not a valid http(s) URL.", u),
			})
			return
		}
		urls = append(urls, u)
	}

	extractedHTML := make([]string, 0, len(req.HTML))
	for _, rawHTML := range req.HTML {
		htmlStr := strings.TrimSpace(rawHTML)
		if htmlStr == "" {
			continue
		}
		if len(htmlStr) > maxHTMLChars {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
				"html": fmt.Sprintf("html must be under %d characters.", maxHTMLChars),
			})
			return
		}
		_, text := extractHTML(strings.NewReader(htmlStr))
		if strings.TrimSpace(text) == "" {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
				"html": "No extractable text found in one of the pasted HTML items.",
			})
			return
		}
		extractedHTML = append(extractedHTML, text)
	}

	if len(urls) == 0 && len(extractedHTML) == 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"urls": "Provide at least one non-empty url or html item.",
		})
		return
	}

	captures := make([]Capture, 0, len(urls)+len(extractedHTML))
	for _, u := range urls {
		capture, err := h.repo.CreateLinkCapture(r.Context(), claims.UserID, u)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		if err := h.enqueueProcessing(r, claims.UserID, claims.OrgID, capture.ID); err != nil {
			capture.Status = StatusFailed
		}
		captures = append(captures, capture)
	}
	for _, text := range extractedHTML {
		capture, err := h.repo.CreateHTMLCapture(r.Context(), claims.UserID, text)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		if err := h.enqueueProcessing(r, claims.UserID, claims.OrgID, capture.ID); err != nil {
			capture.Status = StatusFailed
		}
		captures = append(captures, capture)
	}

	httputil.WriteJSON(w, http.StatusAccepted, captures)
}

func (h *Handler) ListCaptures(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	captures, err := h.repo.ListCaptures(r.Context(), claims.UserID, ListFilter{Status: r.URL.Query().Get("status")})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, captures)
}

func (h *Handler) GetCapture(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	capture, err := h.repo.GetCapture(r.Context(), claims.UserID, chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}

	similar, err := h.similarMatches(r, claims.UserID, capture)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, CaptureDetail{Capture: capture, SimilarEntries: similar})
}

func (h *Handler) similarMatches(r *http.Request, userID string, capture Capture) ([]SimilarMatch, error) {
	if capture.Status != StatusReady || capture.Kind == nil || capture.Title == nil {
		return []SimilarMatch{}, nil
	}
	if *capture.Kind == KindQuestion {
		return h.repo.FindSimilarQuestionCards(r.Context(), userID, *capture.Title)
	}
	entries, err := h.journal.FindSimilarEntries(r.Context(), userID, *capture.Title, "")
	if err != nil {
		return nil, fmt.Errorf("captures.similarMatches: %w", err)
	}
	out := make([]SimilarMatch, len(entries))
	for i, e := range entries {
		out[i] = SimilarMatch{Type: "journal_entry", ID: e.ID, Title: e.Title}
	}
	return out, nil
}

func (h *Handler) Retry(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !h.requireAIConsent(w, r, claims.UserID) {
		return
	}
	id := chi.URLParam(r, "id")
	capture, err := h.repo.GetCapture(r.Context(), claims.UserID, id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if capture.Status != StatusFailed {
		httputil.WriteError(w, http.StatusConflict, "Only a failed capture can be retried.")
		return
	}
	if err := h.enqueueProcessing(r, claims.UserID, claims.OrgID, id); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to queue processing.")
		return
	}
	httputil.WriteJSON(w, http.StatusAccepted, map[string]string{"status": StatusPending})
}

func (h *Handler) Dismiss(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	capture, err := h.repo.GetCapture(r.Context(), claims.UserID, id)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if capture.StorageKey != nil {
		if err := h.storage.Delete(r.Context(), *capture.StorageKey); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to remove the stored file.")
			return
		}
	}
	if err := h.repo.Dismiss(r.Context(), claims.UserID, id); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Promote(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")

	capture, err := h.repo.GetCapture(r.Context(), claims.UserID, id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if capture.Status != StatusReady {
		httputil.WriteError(w, http.StatusConflict, "Only a ready capture can be promoted.")
		return
	}

	var req PromoteRequest
	if r.ContentLength != 0 {
		if !httputil.DecodeJSON(w, r, &req) {
			return
		}
	}

	title := stringOrDefault(req.Title, capture.Title)
	content := stringOrDefault(req.Content, capture.Content)
	category := stringOrDefault(req.Category, capture.Category)
	subcategory := stringOrDefault(req.Subcategory, capture.Subcategory)
	if title == "" || content == "" {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "title and content are required.")
		return
	}

	kind := KindNote
	if capture.Kind != nil {
		kind = *capture.Kind
	}

	switch kind {
	case KindQuestion:
		if req.MergeIntoID != "" {
			if _, err := h.srs.GetCard(r.Context(), req.MergeIntoID, claims.UserID); err != nil {
				writeDomainError(w, err)
				return
			}
			if err := h.repo.LinkPromoted(r.Context(), claims.UserID, id, "", req.MergeIntoID); err != nil {
				writeDomainError(w, err)
				return
			}
			httputil.WriteJSON(w, http.StatusOK, map[string]string{"srs_card_id": req.MergeIntoID})
			return
		}
		card, err := h.srs.CreateCard(r.Context(), claims.UserID, srs.CreateCardRequest{
			Front:      title,
			Back:       content,
			SourceType: "capture",
		})
		if err != nil {
			writeDomainError(w, err)
			return
		}
		if err := h.repo.LinkPromoted(r.Context(), claims.UserID, id, "", card.ID); err != nil {
			writeDomainError(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusCreated, card)

	default:
		if req.MergeIntoID != "" {
			existing, err := h.journal.GetEntry(r.Context(), claims.UserID, req.MergeIntoID)
			if err != nil {
				writeDomainError(w, err)
				return
			}
			updated, err := h.journal.UpdateEntry(r.Context(), claims.UserID, existing.ID, entries.UpdateEntryRequest{
				Content: strPtr(existing.Content + "\n\n---\n\n" + content),
			})
			if err != nil {
				writeDomainError(w, err)
				return
			}
			if err := h.repo.LinkPromoted(r.Context(), claims.UserID, id, updated.ID, ""); err != nil {
				writeDomainError(w, err)
				return
			}
			httputil.WriteJSON(w, http.StatusOK, updated)
			return
		}

		entry, err := h.journal.CreateEntry(r.Context(), claims.UserID, entries.CreateEntryRequest{
			Category:    category,
			Subcategory: subcategory,
			Title:       title,
			Content:     content,
		})
		if err != nil {
			writeDomainError(w, err)
			return
		}
		if err := h.repo.LinkPromoted(r.Context(), claims.UserID, id, entry.ID, ""); err != nil {
			writeDomainError(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusCreated, entry)
	}
}

func stringOrDefault(override *string, fallback *string) string {
	if override != nil {
		return strings.TrimSpace(*override)
	}
	if fallback != nil {
		return *fallback
	}
	return ""
}

func strPtr(s string) *string { return &s }

func extensionForMIME(mime string) string {
	switch mime {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "application/pdf":
		return ".pdf"
	default:
		return ""
	}
}
