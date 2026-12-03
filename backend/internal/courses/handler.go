package courses

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/contentrelease/servable"
	"github.com/redis/go-redis/v9"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/coupons"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/orgstorage"
	"github.com/mindforge/backend/internal/ratelimit"
	"github.com/mindforge/backend/internal/validate"
)

// PermissionManageRefunds gates POST .../refund — mirrors
// backend/db/migrations/024_receipts_refunds.sql.
const PermissionManageRefunds = "payments.manage_refunds"

// PermissionViewAnalytics gates the instructor/org analytics endpoints.
const PermissionViewAnalytics = "courses.view_analytics"

// Course authoring codes. PermissionEdit also gates the drafts view of
// bundles and the full tree of unpublished courses.
const (
	PermissionCreate  = "courses.create"
	PermissionEdit    = "courses.edit"
	PermissionPublish = "courses.publish"
	PermissionDelete  = "courses.delete"
)

const maxUploadSize = 500 << 20 // 500 MB

// CheckoutRequest is what the courses handler asks a CoursePurchaser to
// start. Provider selects which registered payments.Provider handles the
// checkout ("" = the registry's default); CouponCode is optional and
// re-validated/recomputed server-side regardless of what a client displayed.
type CheckoutRequest struct {
	OrgID      string
	UserID     string
	CourseID   string
	Provider   string
	CouponCode string
}

// CheckoutSession is the result of starting a checkout. Exactly one of
// RedirectURL (a hosted checkout page, e.g. Stripe) or ClientParams (fields a
// client-side SDK needs, e.g. Razorpay Checkout.js) is populated — unless
// Status is already "completed" (a zero-total, fully-coupon-covered
// purchase), in which case neither is, since there was nothing to redirect
// the student to.
type CheckoutSession struct {
	PurchaseID    string            `json:"purchase_id"`
	Provider      string            `json:"provider"`
	Status        string            `json:"status"` // "pending" | "completed"
	RedirectURL   string            `json:"redirect_url,omitempty"`
	ClientParams  map[string]string `json:"client_params,omitempty"`
	AmountCents   int               `json:"amount_cents"`
	DiscountCents int               `json:"discount_cents"`
	Currency      string            `json:"currency"`
}

// PurchaseStatus is polled by the frontend's checkout return page — the
// gateway redirect itself never grants access; only a webhook-confirmed
// "completed" status (reflected here) does.
type PurchaseStatus struct {
	PurchaseID string  `json:"purchase_id"`
	Status     string  `json:"status"`
	Enrolled   bool    `json:"enrolled"`
	TicketID   *string `json:"ticket_id,omitempty"`
}

// Receipt is a completed purchase's receipt data. No tax breakdown or GSTIN
// fields — the platform has no GST registration yet, so this is a plain
// payment receipt, not a tax invoice (see docs/infrastructure.md Payments).
// CourseTitle is deliberately absent: the page rendering a receipt already
// has the course loaded from its own fetch, so this doesn't duplicate it.
type Receipt struct {
	PurchaseID    string    `json:"purchase_id"`
	ReceiptNumber *string   `json:"receipt_number"`
	CourseID      string    `json:"course_id"`
	AmountCents   int       `json:"amount_cents"`
	DiscountCents int       `json:"discount_cents"`
	Currency      string    `json:"currency"`
	Provider      string    `json:"provider"`
	Status        string    `json:"status"`
	PurchasedAt   time.Time `json:"purchased_at"`
}

// CoursePurchaser is the narrow capability the courses package needs from
// mentoring.Service to run a paid-course purchase end to end. It is defined
// here (rather than importing the concrete mentoring package) to avoid an
// import cycle: mentoring imports courses for the Enrollment type and
// CreateEnrollmentTx. Unlike the interface this replaced, the DTOs above are
// concrete types owned by this package, so mentoring.Service (which already
// imports courses) can implement this without any `any`-boxing.
type CoursePurchaser interface {
	StartCheckout(ctx context.Context, req CheckoutRequest) (CheckoutSession, error)
	PurchaseStatus(ctx context.Context, orgID, userID, courseID string) (PurchaseStatus, error)
	GetReceipt(ctx context.Context, orgID, userID, purchaseID string) (Receipt, error)
	Refund(ctx context.Context, orgID, purchaseID string) error
}

// conflictError is satisfied by mentoring's ErrAlreadyPurchased (and any
// future sentinel error that represents "this is a conflict, not a server
// fault") without courses needing to import mentoring's concrete error type.
type conflictError interface {
	IsConflict() bool
}

// refundClientError is satisfied by mentoring's clientErr (via errors.As) —
// a refund request the client can fix (e.g. the purchase isn't completed
// yet), not a server fault — without courses needing to import mentoring's
// concrete error type.
type refundClientError interface {
	IsClientError() bool
}

type Handler struct {
	repo      *Repo
	service   *Service
	purchaser CoursePurchaser
	coupons   *coupons.Service
	limiter   *ratelimit.Limiter
	cfg       *config.Config
	authzSvc  *authz.Service
	audit     *authz.AuditRepo
}

// NewHandler wires the courses handler. coupons is imported directly (unlike
// mentoring) since coupons is a leaf package — it depends on neither courses
// nor mentoring, so courses -> coupons introduces no cycle, and PreviewCoupon
// can call it without any interface-boxing indirection. rdb backs the
// per-user coupon-attempt limit (see limitCouponAttempts) — the IP-keyed
// RateLimit middleware cannot carry that, since every browser-facing call
// arrives from the Next.js server on one shared address. authzSvc backs the
// payments.manage_refunds gate on the refund route only (see routes.go).
func NewHandler(repo *Repo, service *Service, purchaser CoursePurchaser, couponsSvc *coupons.Service, rdb *redis.Client, cfg *config.Config, authzSvc *authz.Service) *Handler {
	return &Handler{
		repo: repo, service: service, purchaser: purchaser, coupons: couponsSvc,
		limiter: ratelimit.New(rdb), cfg: cfg, authzSvc: authzSvc,
		audit: authz.NewAuditRepo(repo.Pool()),
	}
}

// recordAudit writes the learner's own enrollment changes to the audit log so
// admins can see them on the user's Audit tab. Best-effort: a logging failure
// must never fail the enrollment itself.
func (h *Handler) recordAudit(r *http.Request, orgID, userID, action, entityType, entityID string) {
	if err := h.audit.Write(r.Context(), orgID, userID, action, entityType, entityID, nil); err != nil {
		slog.Error("courses: record audit", "action", action, "error", err)
	}
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:             {Status: http.StatusNotFound, Message: "Not found."},
	ErrForbidden:            {Status: http.StatusForbidden, Message: "Access denied."},
	ErrConflict:             {Status: http.StatusConflict, Message: "Conflict."},
	servable.ErrNotServable: {Status: http.StatusConflict, Code: "course_not_servable", Message: "This course is temporarily unavailable."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.", func(w http.ResponseWriter, err error) bool {
	if WriteModuleLocked(w, err) {
		return true
	}
	var ve ValidationError
	if !errors.As(err, &ve) {
		return false
	}
	httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{ve.Field: ve.Message})
	return true
})

// WriteModuleLocked answers a ModuleLockedError. It is an httputil.ErrHook,
// shared by every package that gates on CheckModuleAccess.
func WriteModuleLocked(w http.ResponseWriter, err error) bool {
	var locked ModuleLockedError
	if !errors.As(err, &locked) {
		return false
	}
	httputil.WriteErrorCodeWithData(w, http.StatusForbidden, "module_locked", "Complete the previous module to unlock this one.",
		map[string]string{"unlocks_after_module_id": locked.BlockingModuleID})
	return true
}

// ─── Course CRUD ──────────────────────────────────────────────────────────────

type courseCreateReq struct {
	Title                 string     `json:"title"`
	Description           *string    `json:"description"`
	CoverURL              *string    `json:"cover_url"`
	Difficulty            string     `json:"difficulty"`
	Tags                  []string   `json:"tags"`
	EstimatedHours        *float64   `json:"estimated_hours"`
	DurationDays          *int       `json:"duration_days"`
	IsFree                bool       `json:"is_free"`
	Status                string     `json:"status"`
	StartsAt              *time.Time `json:"starts_at"`
	EndsAt                *time.Time `json:"ends_at"`
	DisableCodeRun        bool       `json:"disable_code_run"`
	DisableReflection     bool       `json:"disable_reflection"`
	DisableKnowledgeCheck bool       `json:"disable_knowledge_check"`
	EnforceSequential     bool       `json:"enforce_sequential"`
}

func (h *Handler) CreateCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req courseCreateReq
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	fields := map[string]string{}
	if len(req.Title) < 3 || len(req.Title) > 200 {
		fields["title"] = "Title must be 3–200 characters."
	}
	diff := req.Difficulty
	if diff == "" {
		diff = DifficultyBeginner
	}
	if !IsValidDifficulty(diff) {
		fields["difficulty"] = "Invalid difficulty."
	}
	validate.CheckRange(req.StartsAt, req.EndsAt, fields)
	if req.DurationDays != nil && (*req.DurationDays < 0 || *req.DurationDays > 1095) {
		fields["duration_days"] = "Duration must be between 0 and 1095 days."
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	if req.Tags == nil {
		req.Tags = []string{}
	}

	status := StatusDraft
	if req.Status == StatusPublished {
		status = StatusPublished
	}
	c := Course{
		OrgID:                 claims.OrgID,
		CreatorID:             claims.UserID,
		Title:                 req.Title,
		Slug:                  Slugify(req.Title),
		Description:           req.Description,
		CoverURL:              req.CoverURL,
		Difficulty:            diff,
		Tags:                  req.Tags,
		Status:                status,
		IsFree:                req.IsFree,
		EstimatedHours:        req.EstimatedHours,
		DurationDays:          req.DurationDays,
		StartsAt:              req.StartsAt,
		EndsAt:                req.EndsAt,
		DisableCodeRun:        req.DisableCodeRun,
		DisableReflection:     req.DisableReflection,
		DisableKnowledgeCheck: req.DisableKnowledgeCheck,
		EnforceSequential:     req.EnforceSequential,
	}
	created, err := h.repo.CreateCourse(r.Context(), c)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) GetCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	tree, err := h.service.GetCourseTree(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "courseID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, tree)
}

// GetCourseBySlug resolves a course by its URL slug for the current viewer,
// folding in enrollment/progress/review — the single call the course detail
// page needs instead of fetching the whole catalog to find one course by
// slug plus several more per-course round trips.
func (h *Handler) GetCourseBySlug(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetCourseDetailForViewer(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "slug"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

func (h *Handler) ListCourses(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	filter := CourseFilter{
		Status:     httputil.QueryStr(r, "status"),
		Difficulty: httputil.QueryStr(r, "difficulty"),
		Search:     httputil.QueryStr(r, "q"),
		Limit:      httputil.QueryInt(r, "limit", 20),
		Offset:     httputil.QueryInt(r, "offset", 0),
	}
	// role=instructor means "courses I author" (the instructor-editor pages
	// rely on this to scope drafts to their own owner — see
	// getInstructorCourseBySlug in frontend/lib/server/courses.ts). Any other
	// value, including no role param, is the general browse listing, which
	// ListCourses restricts to published courses regardless of filter.Status.
	if httputil.QueryStr(r, "role") == "instructor" {
		filter.CreatorID = &claims.UserID
	}
	courses, total, err := h.repo.ListCourses(r.Context(), claims.OrgID, filter)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"courses": courses, "total": total})
}

// ListPublicCourses serves the anonymous landing-page catalog. No auth and no
// org scope — the repo only ever returns published courses with is_public set.
func (h *Handler) ListPublicCourses(w http.ResponseWriter, r *http.Request) {
	courses, total, err := h.repo.ListPublicCourses(r.Context(), httputil.QueryInt(r, "limit", 12), httputil.QueryInt(r, "offset", 0))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"courses": courses, "total": total})
}

// GetPublicCourseTree serves a public (is_public, published) course's full
// section/module tree with no auth — backs the anonymous course-learning
// flow (docs/anonymous.md). content_body comes back inline exactly like the
// authenticated tree; the frontend only renders it for notes/system_design
// modules and prompts sign-in for video/pdf/assessment/lab, since those need
// a signed URL or a session tied to a real user that an anonymous visitor
// doesn't have.
func (h *Handler) GetPublicCourseTree(w http.ResponseWriter, r *http.Request) {
	tree, err := h.repo.GetPublicCourseTreeBySlug(r.Context(), httputil.URLParam(r, "slug"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	redactTreeForLearner(&tree)
	httputil.WriteJSON(w, http.StatusOK, tree)
}

type courseUpdateReq struct {
	Title                 string     `json:"title"`
	Description           *string    `json:"description"`
	CoverURL              *string    `json:"cover_url"`
	Difficulty            string     `json:"difficulty"`
	Tags                  []string   `json:"tags"`
	EstimatedHours        *float64   `json:"estimated_hours"`
	DurationDays          *int       `json:"duration_days"`
	PriceCents            int        `json:"price_cents"`
	IsFree                bool       `json:"is_free"`
	IsPublic              bool       `json:"is_public"`
	StartsAt              *time.Time `json:"starts_at"`
	EndsAt                *time.Time `json:"ends_at"`
	DisableCodeRun        bool       `json:"disable_code_run"`
	DisableReflection     bool       `json:"disable_reflection"`
	DisableKnowledgeCheck bool       `json:"disable_knowledge_check"`
	EnforceSequential     bool       `json:"enforce_sequential"`
}

func (h *Handler) UpdateCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req courseUpdateReq
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	fields := map[string]string{}
	validate.CheckRange(req.StartsAt, req.EndsAt, fields)
	if req.DurationDays != nil && (*req.DurationDays < 0 || *req.DurationDays > 1095) {
		fields["duration_days"] = "Duration must be between 0 and 1095 days."
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	c := Course{
		ID:                    httputil.URLParam(r, "courseID"),
		Title:                 req.Title,
		Description:           req.Description,
		CoverURL:              req.CoverURL,
		Difficulty:            req.Difficulty,
		Tags:                  req.Tags,
		EstimatedHours:        req.EstimatedHours,
		DurationDays:          req.DurationDays,
		PriceCents:            req.PriceCents,
		IsFree:                req.IsFree,
		IsPublic:              req.IsPublic,
		StartsAt:              req.StartsAt,
		EndsAt:                req.EndsAt,
		DisableCodeRun:        req.DisableCodeRun,
		DisableReflection:     req.DisableReflection,
		DisableKnowledgeCheck: req.DisableKnowledgeCheck,
		EnforceSequential:     req.EnforceSequential,
	}
	if c.Tags == nil {
		c.Tags = []string{}
	}
	updated, err := h.repo.UpdateCourse(r.Context(), claims.OrgID, c)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) PublishCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.repo.PublishCourse(r.Context(), claims.OrgID, httputil.URLParam(r, "courseID")); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "published"})
}

func (h *Handler) DeleteCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.repo.ArchiveCourse(r.Context(), claims.OrgID, httputil.URLParam(r, "courseID")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ForkCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Title == "" {
		req.Title = "Forked Course"
	}
	fork, err := h.repo.ForkCourse(r.Context(), claims.OrgID, httputil.URLParam(r, "courseID"), claims.UserID, req.Title, Slugify(req.Title))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, fork)
}

// ─── Sections ─────────────────────────────────────────────────────────────────

func (h *Handler) CreateSection(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Title == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"title": "Title is required."})
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	if _, err := h.repo.GetCourse(r.Context(), claims.OrgID, courseID); err != nil {
		writeDomainError(w, err)
		return
	}
	s := CourseSection{CourseID: courseID, Title: req.Title}
	created, err := h.repo.CreateSection(r.Context(), s)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateSection(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	s := CourseSection{ID: httputil.URLParam(r, "sectionID"), Title: req.Title}
	updated, err := h.repo.UpdateSection(r.Context(), claims.OrgID, s)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteSection(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.repo.DeleteSection(r.Context(), claims.OrgID, httputil.URLParam(r, "sectionID")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ReorderSections(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		SectionIDs []string `json:"section_ids"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.repo.ReorderSections(r.Context(), claims.OrgID, httputil.URLParam(r, "courseID"), req.SectionIDs); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Sections reordered."})
}

// ─── Modules ──────────────────────────────────────────────────────────────────

type moduleCreateReq struct {
	CourseID         string     `json:"course_id"`
	Title            string     `json:"title"`
	Type             string     `json:"type"`
	IsFreePreview    bool       `json:"is_free_preview"`
	StorageKey       *string    `json:"storage_key"`
	DurationSeconds  *int       `json:"duration_seconds"`
	ContentBody      *string    `json:"content_body"`
	AssessmentID     *string    `json:"assessment_id"`
	EstimatedMinutes *int       `json:"estimated_minutes"`
	StartsAt         *time.Time `json:"starts_at"`
	EndsAt           *time.Time `json:"ends_at"`
}

// validStorageKey reports whether key is an object key inside orgID's own
// prefix. Keys minted by PresignedUploadURL/UploadAsset always are; anything
// else would let an author point a module at another tenant's object.
func validStorageKey(orgID, key string) bool {
	return strings.HasPrefix(key, "orgs/"+orgID+"/") && !strings.Contains(key, "..")
}

// checkModuleRefs records field errors for a storage_key outside the caller's
// org prefix or an assessment_id that is not in the caller's org.
func (h *Handler) checkModuleRefs(ctx context.Context, orgID string, req moduleCreateReq, fields map[string]string) error {
	if req.StorageKey != nil && *req.StorageKey != "" && !validStorageKey(orgID, *req.StorageKey) {
		fields["storage_key"] = "Invalid storage key."
	}
	if req.AssessmentID != nil && *req.AssessmentID != "" {
		if _, err := uuid.Parse(*req.AssessmentID); err != nil {
			fields["assessment_id"] = "Invalid assessment."
			return nil
		}
		ok, err := h.repo.AssessmentInOrg(ctx, orgID, *req.AssessmentID)
		if err != nil {
			return err
		}
		if !ok {
			fields["assessment_id"] = "Invalid assessment."
		}
	}
	return nil
}

func (h *Handler) CreateModule(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req moduleCreateReq
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	fields := map[string]string{}
	if req.Title == "" {
		fields["title"] = "Title is required."
	}
	validTypes := map[string]bool{ModuleTypeVideo: true, ModuleTypePDF: true, ModuleTypeNotes: true, ModuleTypeAssessment: true}
	if !validTypes[req.Type] {
		fields["type"] = "Type must be video, pdf, notes, or assessment."
	}
	validate.CheckRange(req.StartsAt, req.EndsAt, fields)
	if err := h.checkModuleRefs(r.Context(), claims.OrgID, req, fields); err != nil {
		writeDomainError(w, err)
		return
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	sectionID := httputil.URLParam(r, "sectionID")
	section, err := h.repo.GetSectionForOrg(r.Context(), claims.OrgID, sectionID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	m := CourseModule{
		CourseID:         section.CourseID,
		SectionID:        sectionID,
		Title:            req.Title,
		Type:             req.Type,
		IsFreePreview:    req.IsFreePreview,
		StorageKey:       req.StorageKey,
		DurationSeconds:  req.DurationSeconds,
		ContentBody:      req.ContentBody,
		AssessmentID:     req.AssessmentID,
		EstimatedMinutes: req.EstimatedMinutes,
		StartsAt:         req.StartsAt,
		EndsAt:           req.EndsAt,
	}
	created, err := h.repo.CreateModule(r.Context(), m)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateModule(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req moduleCreateReq
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	fields := map[string]string{}
	if req.Title == "" {
		fields["title"] = "Title is required."
	}
	// Lab modules are provisioned outside this endpoint (see ModuleTypeLab)
	// but must remain editable once they exist on a course.
	validTypes := map[string]bool{
		ModuleTypeVideo: true, ModuleTypePDF: true, ModuleTypeNotes: true,
		ModuleTypeAssessment: true, ModuleTypeLab: true, ModuleTypeCoding: true,
	}
	if !validTypes[req.Type] {
		fields["type"] = "Type must be video, pdf, notes, assessment, lab, or coding."
	}
	validate.CheckRange(req.StartsAt, req.EndsAt, fields)
	if err := h.checkModuleRefs(r.Context(), claims.OrgID, req, fields); err != nil {
		writeDomainError(w, err)
		return
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	m := CourseModule{
		ID:               httputil.URLParam(r, "moduleID"),
		Title:            req.Title,
		Type:             req.Type,
		IsFreePreview:    req.IsFreePreview,
		StorageKey:       req.StorageKey,
		DurationSeconds:  req.DurationSeconds,
		ContentBody:      req.ContentBody,
		AssessmentID:     req.AssessmentID,
		EstimatedMinutes: req.EstimatedMinutes,
		StartsAt:         req.StartsAt,
		EndsAt:           req.EndsAt,
	}
	updated, released, err := h.repo.UpdateModule(r.Context(), claims.OrgID, m)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	h.service.DeleteAssetObject(r.Context(), released)
	httputil.WriteJSON(w, http.StatusOK, updated)
}

// UpdateModuleLabRequired toggles a lab module's per-placement Required flag.
//
//	PATCH /api/modules/{moduleID}/lab-required
func (h *Handler) UpdateModuleLabRequired(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		IsRequired bool `json:"is_required"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	updated, err := h.repo.SetModuleLabRequired(r.Context(), claims.OrgID, httputil.URLParam(r, "moduleID"), req.IsRequired)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, updated)
}

// SetNotesModuleLab attaches (or, with a null lab_id, detaches) the lab a
// notes lesson launches via its [[lab]] marker / right-rail hero.
//
//	PUT /api/modules/{moduleID}/lab
func (h *Handler) SetNotesModuleLab(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		LabID *string `json:"lab_id"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.LabID != nil {
		if _, err := uuid.Parse(*req.LabID); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "Field 'lab_id' must be a valid UUID.")
			return
		}
	}
	updated, err := h.repo.SetNotesModuleLab(r.Context(), claims.OrgID, httputil.URLParam(r, "moduleID"), req.LabID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteModule(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	released, err := h.repo.SoftDeleteModule(r.Context(), claims.OrgID, httputil.URLParam(r, "moduleID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	h.service.DeleteAssetObject(r.Context(), released)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ReorderModules(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		ModuleIDs []string `json:"module_ids"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.repo.ReorderModules(r.Context(), claims.OrgID, httputil.URLParam(r, "sectionID"), req.ModuleIDs); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Modules reordered."})
}

// ─── Upload ───────────────────────────────────────────────────────────────────

func (h *Handler) GetUploadURL(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		CourseID  string `json:"course_id"`
		ModuleID  string `json:"module_id"`
		MimeType  string `json:"mime_type"`
		SizeBytes int64  `json:"size_bytes"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.MimeType == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"mime_type": "MIME type required."})
		return
	}
	if req.SizeBytes <= 0 || req.SizeBytes > MaxPresignedUploadBytes {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"size_bytes": "File size must be between 1 byte and 2 GB."})
		return
	}
	uploadURL, fields, key, err := h.service.PresignedUploadURL(r.Context(), claims.OrgID, req.CourseID, req.ModuleID, req.MimeType, req.SizeBytes)
	if orgstorage.WriteLimitError(w, err) {
		return
	}
	if errors.Is(err, ErrUnsupportedMime) {
		httputil.WriteError(w, http.StatusUnsupportedMediaType, "Unsupported file type.")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusServiceUnavailable, "Storage unavailable.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"upload_url": uploadURL, "upload_fields": fields, "storage_key": key})
}

// UploadAsset accepts a multipart/form-data upload ("file" field), stores it, and
// returns { url, storage_key }. Used by the course-creation wizard for direct uploads.
func (h *Handler) UploadAsset(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		httputil.WriteMultipartParseError(w, err, "File too large (max 500 MB).")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Field 'file' is required.")
		return
	}
	defer file.Close()

	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		httputil.WriteError(w, http.StatusBadRequest, "Failed to read file.")
		return
	}
	contentType, err := CheckUploadMime(header.Header.Get("Content-Type"), head[:n])
	if err != nil {
		httputil.WriteError(w, http.StatusUnsupportedMediaType, "Unsupported file type.")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Failed to read file.")
		return
	}
	url, key, err := h.service.UploadAsset(r.Context(), claims.OrgID, contentType, header.Size, file)
	if orgstorage.WriteLimitError(w, err) {
		return
	}
	if errors.Is(err, ErrUnsupportedMime) {
		httputil.WriteError(w, http.StatusUnsupportedMediaType, "Unsupported file type.")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusServiceUnavailable, "Storage unavailable.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"url": url, "storage_key": key})
}
