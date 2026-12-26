package courses

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/billing"
	"github.com/mindforge/backend/internal/contentrelease/servable"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/coupons"
	"github.com/mindforge/backend/internal/geo"
	"github.com/mindforge/backend/internal/orgstorage"
	"github.com/mindforge/backend/internal/validate"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

const PermissionManageRefunds = "payments.manage_refunds"

const PermissionViewAnalytics = "courses.view_analytics"

const (
	PermissionCreate  = "courses.create"
	PermissionEdit    = "courses.edit"
	PermissionPublish = "courses.publish"
	PermissionDelete  = "courses.delete"
)

const maxUploadSize = 500 << 20

type CheckoutRequest struct {
	OrgID      string
	UserID     string
	CourseID   string
	Provider   string
	CouponCode string
	Gift       *billing.GiftInput
}

type CheckoutSession struct {
	PurchaseID    string            `json:"purchase_id"`
	Provider      string            `json:"provider"`
	Status        string            `json:"status"`
	RedirectURL   string            `json:"redirect_url,omitempty"`
	ClientParams  map[string]string `json:"client_params,omitempty"`
	AmountCents   int               `json:"amount_cents"`
	DiscountCents int               `json:"discount_cents"`
	Currency      string            `json:"currency"`
	DiscountType  string            `json:"discount_type,omitempty"`
	PPPPercent    int               `json:"ppp_percent,omitempty"`
	TaxCents      int               `json:"tax_cents"`
}

type PurchaseStatus struct {
	PurchaseID string  `json:"purchase_id"`
	Status     string  `json:"status"`
	Enrolled   bool    `json:"enrolled"`
	TicketID   *string `json:"ticket_id,omitempty"`
	Reason     *string `json:"failure_reason,omitempty"`
}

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

type CoursePurchaser interface {
	StartCheckout(ctx context.Context, req CheckoutRequest) (CheckoutSession, error)
	PurchaseStatus(ctx context.Context, orgID, userID, courseID string) (PurchaseStatus, error)
	GetReceipt(ctx context.Context, orgID, userID, purchaseID string) (Receipt, error)
	Refund(ctx context.Context, orgID, purchaseID string) error
}

type conflictError interface {
	IsConflict() bool
}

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

func NewHandler(repo *Repo, service *Service, purchaser CoursePurchaser, couponsSvc *coupons.Service, rdb *redis.Client, cfg *config.Config, authzSvc *authz.Service) *Handler {
	return &Handler{
		repo: repo, service: service, purchaser: purchaser, coupons: couponsSvc,
		limiter: ratelimit.New(rdb), cfg: cfg, authzSvc: authzSvc,
		audit: authz.NewAuditRepo(repo.Pool()),
	}
}

func (h *Handler) recordAudit(r *http.Request, orgID, userID, action, entityType, entityID string) {
	if err := h.audit.Write(r.Context(), orgID, userID, action, entityType, entityID, nil); err != nil {
		slog.Error("courses: record audit", "action", action, "error", err)
	}
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:             {Status: http.StatusNotFound, Message: "Not found."},
	ErrForbidden:            {Status: http.StatusForbidden, Message: "Access denied."},
	ErrConflict:             {Status: http.StatusConflict, Message: "Conflict."},
	ErrVideoStorage:         {Status: http.StatusServiceUnavailable, Code: "video_storage_unavailable", Message: "Video storage is not available right now. Try again in a few minutes."},
	servable.ErrNotServable: {Status: http.StatusConflict, Code: "course_not_servable", Message: "This course is temporarily unavailable."},
	geo.ErrNotAllowed:       {Status: http.StatusForbidden, Code: "geo_not_allowed", Message: "This course is not available in your country."},
	geo.ErrBlocked:          {Status: http.StatusForbidden, Code: "geo_blocked", Message: "This course is blocked in your country."},
	geo.ErrUnknownCountry:   {Status: http.StatusForbidden, Code: "geo_unknown_country", Message: "We couldn't tell which country you are in, so this course can't be opened here."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.", func(w http.ResponseWriter, err error) bool {
	if WriteModuleLocked(w, err) {
		return true
	}
	var blocked PublishBlockedError
	if errors.As(err, &blocked) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, blocked.Problems)
		return true
	}
	var ve ValidationError
	if !errors.As(err, &ve) {
		return false
	}
	httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{ve.Field: ve.Message})
	return true
})

func WriteModuleLocked(w http.ResponseWriter, err error) bool {
	var locked ModuleLockedError
	if !errors.As(err, &locked) {
		return false
	}
	message := locked.Reason
	if message == "" {
		message = "Complete the previous module to unlock this one."
	}
	data := map[string]string{"unlocks_after_module_id": locked.BlockingModuleID}
	if locked.UnlocksAt != nil {
		data["unlocks_at"] = locked.UnlocksAt.UTC().Format(time.RFC3339)
	}
	httputil.WriteErrorCodeWithData(w, http.StatusForbidden, "module_locked", message, data)
	return true
}

type courseCreateReq struct {
	Title                 string     `json:"title"`
	Description           *string    `json:"description"`
	CoverURL              *string    `json:"cover_url"`
	Difficulty            string     `json:"difficulty"`
	Tags                  []string   `json:"tags"`
	EstimatedHours        *float64   `json:"estimated_hours"`
	DurationDays          *int       `json:"duration_days"`
	PriceCents            int        `json:"price_cents"`
	IsFree                bool       `json:"is_free"`
	StartsAt              *time.Time `json:"starts_at"`
	EndsAt                *time.Time `json:"ends_at"`
	DisableCodeRun        bool       `json:"disable_code_run"`
	DisableReflection     bool       `json:"disable_reflection"`
	DisableKnowledgeCheck bool       `json:"disable_knowledge_check"`
	EnforceSequential     bool       `json:"enforce_sequential"`
	PPPEnabled            *bool      `json:"ppp_enabled"`
}

// maxPriceCents keeps price_cents far from int4 overflow.
const maxPriceCents = 10_000_000

func checkPrice(priceCents int, isFree bool, fields map[string]string) {
	switch {
	case priceCents < 0:
		fields["price_cents"] = "Price can't be negative."
	case priceCents > maxPriceCents:
		fields["price_cents"] = "Price is too high."
	case isFree && priceCents > 0:
		fields["price_cents"] = "A free course can't have a price."
	}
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
	checkPrice(req.PriceCents, req.IsFree, fields)
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	if req.Tags == nil {
		req.Tags = []string{}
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
		Status:                StatusDraft,
		PriceCents:            req.PriceCents,
		IsFree:                req.IsFree,
		EstimatedHours:        req.EstimatedHours,
		DurationDays:          req.DurationDays,
		StartsAt:              req.StartsAt,
		EndsAt:                req.EndsAt,
		DisableCodeRun:        req.DisableCodeRun,
		DisableReflection:     req.DisableReflection,
		DisableKnowledgeCheck: req.DisableKnowledgeCheck,
		EnforceSequential:     req.EnforceSequential,
		PPPEnabled:            req.PPPEnabled == nil || *req.PPPEnabled,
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
	courseID := httputil.URLParam(r, "courseID")
	if uuid.Validate(courseID) != nil {
		h.writeCourseBySlug(w, r, claims.OrgID, claims.UserID, courseID)
		return
	}
	tree, err := h.service.GetCourseTree(r.Context(), claims.OrgID, claims.UserID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, tree)
}

func (h *Handler) GetCourseBySlug(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	h.writeCourseBySlug(w, r, claims.OrgID, claims.UserID, httputil.URLParam(r, "slug"))
}

func (h *Handler) writeCourseBySlug(w http.ResponseWriter, r *http.Request, orgID, userID, slug string) {
	detail, err := h.service.GetCourseDetailForViewer(r.Context(), orgID, userID, slug)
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

func (h *Handler) ListPublicCourses(w http.ResponseWriter, r *http.Request) {
	courses, total, err := h.repo.ListPublicCourses(r.Context(), httputil.QueryInt(r, "limit", 12), httputil.QueryInt(r, "offset", 0))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"courses": courses, "total": total})
}

func (h *Handler) GetPublicCourseTree(w http.ResponseWriter, r *http.Request) {
	tree, err := h.repo.GetPublicCourseTreeBySlug(r.Context(), httputil.URLParam(r, "slug"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if err := h.service.LockPublicTree(r.Context(), &tree); err != nil {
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
	PPPEnabled            *bool      `json:"ppp_enabled"`
}

func updateReqFrom(c Course) courseUpdateReq {
	return courseUpdateReq{
		Title:                 c.Title,
		Description:           c.Description,
		CoverURL:              c.CoverURL,
		Difficulty:            c.Difficulty,
		Tags:                  c.Tags,
		EstimatedHours:        c.EstimatedHours,
		PriceCents:            c.PriceCents,
		IsFree:                c.IsFree,
		IsPublic:              c.IsPublic,
		StartsAt:              c.StartsAt,
		EndsAt:                c.EndsAt,
		DisableCodeRun:        c.DisableCodeRun,
		DisableReflection:     c.DisableReflection,
		DisableKnowledgeCheck: c.DisableKnowledgeCheck,
		EnforceSequential:     c.EnforceSequential,
	}
}

func slugAfterRename(c Course, title string) string {
	if c.Status != StatusDraft || c.Title == title {
		return c.Slug
	}
	return Slugify(title)
}

func (h *Handler) UpdateCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	current, err := h.repo.GetCourse(r.Context(), claims.OrgID, httputil.URLParam(r, "courseID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	req := updateReqFrom(current)
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	fields := map[string]string{}
	if len(req.Title) < 3 || len(req.Title) > 200 {
		fields["title"] = "Title must be 3–200 characters."
	}
	if !IsValidDifficulty(req.Difficulty) {
		fields["difficulty"] = "Invalid difficulty."
	}
	validate.CheckRange(req.StartsAt, req.EndsAt, fields)
	if req.DurationDays != nil && (*req.DurationDays < 0 || *req.DurationDays > 1095) {
		fields["duration_days"] = "Duration must be between 0 and 1095 days."
	}
	checkPrice(req.PriceCents, req.IsFree, fields)
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	c := Course{
		ID:                    current.ID,
		Slug:                  slugAfterRename(current, req.Title),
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
	updated, err := h.repo.UpdateCourse(r.Context(), claims.OrgID, c, req.PPPEnabled)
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

func (h *Handler) RestoreCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.repo.RestoreCourse(r.Context(), claims.OrgID, httputil.URLParam(r, "courseID")); err != nil {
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

func validStorageKey(orgID, key string) bool {
	return strings.HasPrefix(key, "orgs/"+orgID+"/") && !strings.Contains(key, "..")
}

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
	if req.StorageKey != nil && isVideoKey(*req.StorageKey) {
		fields["storage_key"] = "Create the lesson first, then upload its video."
	}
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
