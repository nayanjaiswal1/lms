package contentrelease

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/ratelimit"
)

const (
	// MaxRequestBytes is the hard cap on an import request body: the archive
	// cap plus room for the multipart framing.
	MaxRequestBytes = MaxArchiveBytes + 1<<20
	// ImportSemaphoreKey is the Redis key of the cross-replica cap on ingests in flight.
	ImportSemaphoreKey = "content:import:inflight"
	// maxConcurrentImports bounds archives being parsed and stored at once
	// across all replicas (each holds up to MaxArchiveBytes plus its expansion in memory).
	maxConcurrentImports = 2
	// importLeaseTTL bounds how long a crashed replica can hold an import slot.
	importLeaseTTL = 2 * time.Minute
	// An org may start orgImportLimit imports per orgImportWindow.
	orgImportLimit  = 6
	orgImportWindow = 10 * time.Minute
	// uploadField is the multipart field holding the .tgz written by `mf build`.
	uploadField = "file"
)

// Permission codes (migration 039).
const (
	PermissionImport = "content.import"
	PermissionRead   = "content.read"
	// PermissionApprove (migration 044) decides release approval requests.
	PermissionApprove = "content.approve"
)

// Handler serves the tenant content-release API.
type Handler struct {
	svc      *Service
	verifier *Verifier
	limiter  *ratelimit.Limiter
	imports  *ratelimit.Semaphore
}

func NewHandler(svc *Service, verifier *Verifier, rdb *redis.Client) *Handler {
	return &Handler{svc: svc, verifier: verifier, limiter: ratelimit.New(rdb), imports: ratelimit.NewSemaphore(rdb)}
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:             {Status: http.StatusNotFound, Message: "Not found."},
	ErrNoRelease:            {Status: http.StatusNotFound, Message: "No verified release exists."},
	ErrTooLarge:             {Status: http.StatusRequestEntityTooLarge, Message: "Archive is too large."},
	ErrSlugTaken:            {Status: http.StatusConflict, Code: "slug_taken", Message: "A course with this slug already exists."},
	ErrNotVerified:          {Status: http.StatusConflict, Code: "not_verified", Message: "The release has not passed verification."},
	ErrNotApproved:          {Status: http.StatusConflict, Code: "not_approved", Message: "The release has not been approved."},
	ErrSelfApproval:         {Status: http.StatusConflict, Code: "self_approval", Message: "You cannot approve your own submission."},
	ErrInvalidTransition:    {Status: http.StatusConflict, Code: "invalid_transition", Message: "The release cannot move to that status."},
	ErrNoVerifyRuntime:      {Status: http.StatusServiceUnavailable, Code: "verify_runtime_unavailable", Message: "This server has no isolated, disk-capped sandbox runtime to verify bundles."},
	ErrVerifyBacklog:        {Status: http.StatusTooManyRequests, Code: "verify_backlog", Message: "Too many verifications are in progress for this organization. Try again when one finishes."},
	pagination.ErrBadCursor: {Status: http.StatusBadRequest, Message: "Invalid cursor."},
	ErrInvalid:              {Status: http.StatusBadRequest, Code: "invalid_bundle"}, // message = the validation detail
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

func orgID(w http.ResponseWriter, r *http.Request) (string, bool) {
	oc, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return "", false
	}
	return oc.OrgID, true
}

// gzipMagic is the first two bytes of every gzip stream (the .tgz bundle format).
var gzipMagic = [2]byte{0x1f, 0x8b}

// Import ingests an uploaded bundle as a draft release. Re-uploading a bundle
// the org already holds returns the existing release (200).
func (h *Handler) Import(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	if ok, wait := h.limiter.Allow(r.Context(), "content:import:org:"+org, orgImportLimit, orgImportWindow); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(wait)))
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many imports. Try again later.")
		return
	}
	lease, err := h.imports.TryAcquire(r.Context(), ImportSemaphoreKey, maxConcurrentImports, importLeaseTTL)
	if err != nil {
		slog.Error("contentrelease: import semaphore", "error", err)
		httputil.WriteError(w, http.StatusServiceUnavailable, "Imports are temporarily unavailable.")
		return
	}
	if lease == nil {
		w.Header().Set("Retry-After", "15")
		httputil.WriteError(w, http.StatusTooManyRequests, "The server is busy importing other bundles. Try again shortly.")
		return
	}
	defer lease.Release()
	r.Body = http.MaxBytesReader(w, r.Body, MaxRequestBytes)
	mr, err := r.MultipartReader()
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Expected a multipart/form-data upload.")
		return
	}
	var archive []byte
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			httputil.WriteMultipartParseError(w, err, "Archive is too large.")
			return
		}
		if part.FormName() != uploadField {
			continue
		}
		archive, err = ReadCapped(part)
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) || errors.Is(err, ErrTooLarge) {
				httputil.WriteError(w, http.StatusRequestEntityTooLarge, "Archive is too large.")
				return
			}
			httputil.WriteMultipartParseError(w, err, "Archive is too large.")
			return
		}
		break
	}
	if len(archive) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "Upload the bundle as the \""+uploadField+"\" field.")
		return
	}
	if len(archive) < len(gzipMagic) || archive[0] != gzipMagic[0] || archive[1] != gzipMagic[1] {
		httputil.WriteError(w, http.StatusBadRequest, "The upload must be a gzip-compressed tar (.tgz) bundle built by `mf build`.")
		return
	}
	res, err := h.svc.Ingest(r.Context(), org, claims.UserID, archive)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	status := http.StatusOK
	if res.Created {
		status = http.StatusCreated
	}
	httputil.WriteJSON(w, status, map[string]any{"release": res.Release, "created": res.Created})
}

// List pages the org's releases, optionally of one course (?course_id=).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	courseID := httputil.QueryStr(r, "course_id")
	if courseID != "" {
		if _, err := uuid.Parse(courseID); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "course_id must be a UUID.")
			return
		}
	}
	p, err := pagination.ParseParams(r.URL.Query())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	page, err := h.svc.ListReleases(r.Context(), org, courseID, p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// Verify queues the release's verification (202 with the job status; poll
// GET .../verify). A release that is already verified answers 200 directly.
func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	st, err := h.verifier.Start(r.Context(), org, httputil.URLParam(r, "releaseID"))
	if err != nil {
		if errors.Is(err, ErrVerifyBacklog) {
			w.Header().Set("Retry-After", "60")
		}
		writeDomainError(w, err)
		return
	}
	status := http.StatusAccepted
	if st.State == "done" {
		status = http.StatusOK
	}
	httputil.WriteJSON(w, status, st)
}

// VerifyStatus reports the release's latest verification job: state, and once
// finished the per-lab result or the failure.
func (h *Handler) VerifyStatus(w http.ResponseWriter, r *http.Request) {
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	st, err := h.verifier.Status(r.Context(), org, httputil.URLParam(r, "releaseID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, st)
}

// Yank withdraws a release; see Service.Yank for what happens to the active one.
func (h *Handler) Yank(w http.ResponseWriter, r *http.Request) {
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.svc.Yank(r.Context(), org, httputil.URLParam(r, "releaseID"), req.Reason); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Pin makes the org serve one verified release of a course, or (null) the latest.
func (h *Handler) Pin(w http.ResponseWriter, r *http.Request) {
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	if _, err := uuid.Parse(courseID); err != nil {
		writeDomainError(w, ErrNotFound)
		return
	}
	var req struct {
		ReleaseID *string `json:"release_id"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.ReleaseID != nil {
		if _, err := uuid.Parse(*req.ReleaseID); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "release_id must be a UUID or null.")
			return
		}
	}
	if err := h.svc.Pin(r.Context(), org, courseID, req.ReleaseID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Submit asks the org's approvers to approve a verified release.
func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Submit(r.Context(), org, httputil.URLParam(r, "releaseID"), claims.UserID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Approve approves a pending request (comment optional).
func (h *Handler) Approve(w http.ResponseWriter, r *http.Request) {
	h.decide(w, r, h.svc.Approve)
}

// Reject declines a pending request; the comment is required.
func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {
	h.decide(w, r, h.svc.Reject)
}

func (h *Handler) decide(w http.ResponseWriter, r *http.Request, do func(ctx context.Context, orgID, releaseID, userID, comment string) error) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	var req struct {
		Comment string `json:"comment"`
	}
	if r.ContentLength != 0 && !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := do(r.Context(), org, httputil.URLParam(r, "releaseID"), claims.UserID, req.Comment); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListPending pages the org's pending approval requests.
func (h *Handler) ListPending(w http.ResponseWriter, r *http.Request) {
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	p, err := pagination.ParseParams(r.URL.Query())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	page, err := h.svc.ListPending(r.Context(), org, p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}
