package sessions

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/billing"
	"github.com/mindforge/backend/internal/payments"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	service *Service
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:              {Status: http.StatusNotFound, Message: "Not found."},
	ErrForbidden:             {Status: http.StatusForbidden, Message: "You do not have permission to do that."},
	ErrBookingDisabled:       {Status: http.StatusForbidden, Message: "Session booking is turned off for your organization."},
	ErrSlotTaken:             {Status: http.StatusConflict, Message: "That slot was just booked by someone else. Pick another time."},
	ErrInsufficientCredits:   {Status: http.StatusPaymentRequired, Message: "You have no session credits left. Buy a pack to book another session."},
	ErrTooManyUpcoming:       {Status: http.StatusConflict, Message: "You have reached the limit of upcoming sessions. Complete or cancel one first."},
	ErrPackSold:              {Status: http.StatusConflict, Message: "Someone has already bought this pack, so its records must stay. Make it inactive instead."},
	ErrFreePackClaimed:       {Status: http.StatusConflict, Message: "You have already claimed this free pack."},
	billing.ErrAddressNeeded: {Status: http.StatusUnprocessableEntity, Message: "Add your billing address on the Invoices page in settings first."},
	ErrInvalid:               {Status: http.StatusUnprocessableEntity},

	payments.ErrUnknownProvider:  {Status: http.StatusUnprocessableEntity, Message: "Unknown payment provider."},
	payments.ErrUnsupportedRoute: {Status: http.StatusUnprocessableEntity, Message: "We can't take payments in your country and currency yet."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

func parseRange(r *http.Request) (time.Time, time.Time, error) {
	now := time.Now()
	from, to := now, now.AddDate(0, 0, 14)
	if v := r.URL.Query().Get("from"); v != "" {
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		from = parsed
	}
	if v := r.URL.Query().Get("to"); v != "" {
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		to = parsed
	}
	return from, to, nil
}

func (h *Handler) GetConfig(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	cfg, err := h.service.GetConfig(r.Context(), claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	credits, err := h.service.Credits(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"config":  cfg,
		"balance": credits.Balance,
	})
}

func (h *Handler) UpdateConfig(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req Config
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	req.OrgID = claims.OrgID
	cfg, err := h.service.UpdateConfig(r.Context(), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cfg)
}

func (h *Handler) GetMyAvailability(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	rules, exceptions, err := h.service.ListAvailability(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"rules": rules, "exceptions": exceptions})
}

func (h *Handler) ReplaceMyAvailability(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Rules []AvailabilityRule `json:"rules"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	rules, err := h.service.ReplaceAvailability(r.Context(), claims.OrgID, claims.UserID, req.Rules)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"rules": rules})
}

func (h *Handler) AddException(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req AvailabilityException
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	req.OrgID = claims.OrgID
	req.MentorID = claims.UserID
	created, err := h.service.AddException(r.Context(), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) DeleteException(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteException(r.Context(), claims.OrgID, claims.UserID, chi.URLParam(r, "exceptionID")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetSlots(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	from, to, err := parseRange(r)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "from and to must be RFC3339 timestamps.")
		return
	}
	slots, err := h.service.Slots(r.Context(), claims.OrgID, chi.URLParam(r, "mentorID"), from, to)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"slots": slots})
}

func (h *Handler) Book(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		MentorID   string    `json:"mentor_id"`
		StudentID  string    `json:"student_id"`
		Title      string    `json:"title"`
		Agenda     string    `json:"agenda"`
		MeetingURL string    `json:"meeting_url"`
		StartsAt   time.Time `json:"starts_at"`
		EndsAt     time.Time `json:"ends_at"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.StudentID == "" && req.MentorID != claims.UserID {
		req.StudentID = claims.UserID
	}

	session, err := h.service.Book(r.Context(), BookRequest{
		OrgID: claims.OrgID, CallerID: claims.UserID, MentorID: req.MentorID,
		StudentID: req.StudentID, Title: req.Title, Agenda: req.Agenda,
		MeetingURL: req.MeetingURL, StartsAt: req.StartsAt, EndsAt: req.EndsAt,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, session)
}

func (h *Handler) BookForGroup(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		MentorID   string    `json:"mentor_id"`
		Title      string    `json:"title"`
		Agenda     string    `json:"agenda"`
		MeetingURL string    `json:"meeting_url"`
		StartsAt   time.Time `json:"starts_at"`
		EndsAt     time.Time `json:"ends_at"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	session, err := h.service.Book(r.Context(), BookRequest{
		OrgID: claims.OrgID, CallerID: claims.UserID, MentorID: req.MentorID,
		GroupID: chi.URLParam(r, "groupID"), Title: req.Title, Agenda: req.Agenda,
		MeetingURL: req.MeetingURL, StartsAt: req.StartsAt, EndsAt: req.EndsAt,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, session)
}

func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	limit := httputil.QueryInt(r, "limit", 0)
	list, err := h.service.ListSessions(r.Context(), claims.OrgID, claims.UserID, r.URL.Query().Get("scope"), limit)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"sessions": list})
}

func (h *Handler) GetSession(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetDetail(r.Context(), claims.OrgID, chi.URLParam(r, "sessionID"), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}

	if !httputil.DecodeJSONAllowEmpty(w, r, &req) {
		return
	}

	result, err := h.service.Cancel(r.Context(), claims.OrgID, chi.URLParam(r, "sessionID"), claims.UserID, req.Reason)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) Reschedule(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		StartsAt time.Time `json:"starts_at"`
		EndsAt   time.Time `json:"ends_at"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	session, err := h.service.Reschedule(r.Context(), claims.OrgID, chi.URLParam(r, "sessionID"), claims.UserID, req.StartsAt, req.EndsAt)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, session)
}

func (h *Handler) RetryLink(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.service.RetryLink(r.Context(), claims.OrgID, chi.URLParam(r, "sessionID"), claims.UserID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h *Handler) SetOutcome(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	session, err := h.service.SetOutcome(r.Context(), claims.OrgID, chi.URLParam(r, "sessionID"), claims.UserID, req.Status)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, session)
}

func (h *Handler) SubmitFeedback(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Rating  int    `json:"rating"`
		Comment string `json:"comment"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	feedback, err := h.service.SubmitFeedback(r.Context(), claims.OrgID, chi.URLParam(r, "sessionID"), claims.UserID, req.Rating, req.Comment)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, feedback)
}

func (h *Handler) SaveNotes(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Body             string `json:"body"`
		VisibleToStudent bool   `json:"visible_to_student"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	notes, err := h.service.SaveNotes(r.Context(), claims.OrgID, chi.URLParam(r, "sessionID"), claims.UserID, req.Body, req.VisibleToStudent)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, notes)
}

func (h *Handler) GetMenteeProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	progress, err := h.service.MenteeProgress(r.Context(), claims.OrgID, claims.UserID, chi.URLParam(r, "studentID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, progress)
}

func (h *Handler) GetCredits(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	summary, err := h.service.Credits(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

func (h *Handler) ListPacks(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	packs, err := h.service.ListPacks(r.Context(), claims.OrgID, r.URL.Query().Get("all") != "true")
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"packs": packs})
}

func (h *Handler) SavePack(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req CreditPack
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	req.OrgID = claims.OrgID
	req.ID = chi.URLParam(r, "packID")
	pack, err := h.service.SavePack(r.Context(), req, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, pack)
}

func (h *Handler) DeletePack(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	packID := chi.URLParam(r, "packID")
	if uuid.Validate(packID) != nil {
		writeDomainError(w, ErrNotFound)
		return
	}
	if err := h.service.repo.DeletePack(r.Context(), claims.OrgID, packID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) BuyPack(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Provider string `json:"provider"`
	}
	if !httputil.DecodeJSONAllowEmpty(w, r, &req) {
		return
	}

	checkout, err := h.service.StartPackCheckout(r.Context(), claims.OrgID, claims.UserID, chi.URLParam(r, "packID"), req.Provider)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, checkout)
}

func (h *Handler) GrantCredits(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		UserID string `json:"user_id"`
		Delta  int    `json:"delta"`
		Note   string `json:"note"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	balance, err := h.service.GrantCredits(r.Context(), claims.OrgID, req.UserID, req.Delta, req.Note, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"balance": balance})
}

func (h *Handler) RecordPayment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		UserID      string `json:"user_id"`
		Credits     int    `json:"credits"`
		AmountCents int    `json:"amount_cents"`
		Note        string `json:"note"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if uuid.Validate(req.UserID) != nil {
		writeDomainError(w, ErrNotFound)
		return
	}
	balance, err := h.service.RecordPayment(r.Context(), claims.OrgID, req.UserID, req.Credits, req.AmountCents, strings.TrimSpace(req.Note), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"balance": balance})
}

func (h *Handler) RefundPack(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.service.RefundPack(r.Context(), claims.OrgID, chi.URLParam(r, "purchaseID")); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": PurchaseStatusRefunded})
}
