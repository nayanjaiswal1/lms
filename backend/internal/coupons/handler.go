package coupons

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/pagination"
)

type Handler struct {
	service *Service
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound: {Status: http.StatusNotFound, Message: "Coupon not found."},
	ErrInvalid:  {Status: http.StatusUnprocessableEntity},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

type couponResponse struct {
	ID               string     `json:"id"`
	Code             string     `json:"code"`
	Description      string     `json:"description"`
	DiscountType     string     `json:"discount_type"`
	DiscountValue    int        `json:"discount_value"`
	MaxDiscountCents *int       `json:"max_discount_cents,omitempty"`
	CourseIDs        []string   `json:"course_ids"`
	MaxRedemptions   *int       `json:"max_redemptions,omitempty"`
	RedeemedCount    int        `json:"redeemed_count"`
	MinPurchaseCents int        `json:"min_purchase_cents"`
	MaxPerUser       int        `json:"max_per_user"`
	StartsAt         *time.Time `json:"starts_at,omitempty"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
	IsActive         bool       `json:"is_active"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func toCouponResponse(c Coupon) couponResponse {
	courseIDs := c.CourseIDs
	if courseIDs == nil {
		courseIDs = []string{}
	}
	return couponResponse{
		ID: c.ID, Code: c.Code, Description: c.Description,
		DiscountType: c.DiscountType, DiscountValue: c.DiscountValue, MaxDiscountCents: c.MaxDiscountCents,
		CourseIDs: courseIDs, MaxRedemptions: c.MaxRedemptions, RedeemedCount: c.RedeemedCount,
		MinPurchaseCents: c.MinPurchaseCents, MaxPerUser: c.MaxPerUser,
		StartsAt: c.StartsAt, ExpiresAt: c.ExpiresAt, IsActive: c.IsActive,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

type createCouponRequest struct {
	Code             string     `json:"code"`
	Description      string     `json:"description"`
	DiscountType     string     `json:"discount_type"`
	DiscountValue    int        `json:"discount_value"`
	MaxDiscountCents *int       `json:"max_discount_cents"`
	CourseIDs        []string   `json:"course_ids"`
	MaxRedemptions   *int       `json:"max_redemptions"`
	MinPurchaseCents int        `json:"min_purchase_cents"`
	MaxPerUser       *int       `json:"max_per_user"`
	StartsAt         *time.Time `json:"starts_at"`
	ExpiresAt        *time.Time `json:"expires_at"`
}

func perUserOrDefault(n *int) int {
	if n == nil {
		return 1
	}
	return *n
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req createCouponRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	createdBy := claims.UserID
	c, err := h.service.Create(r.Context(), Coupon{
		OrgID: claims.OrgID, Code: req.Code, Description: req.Description,
		DiscountType: req.DiscountType, DiscountValue: req.DiscountValue, MaxDiscountCents: req.MaxDiscountCents,
		MaxRedemptions: req.MaxRedemptions, StartsAt: req.StartsAt, ExpiresAt: req.ExpiresAt, CreatedBy: &createdBy,
		MinPurchaseCents: req.MinPurchaseCents, MaxPerUser: perUserOrDefault(req.MaxPerUser),
	}, req.CourseIDs)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, toCouponResponse(c))
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	includeInactive := r.URL.Query().Get("include_inactive") == "true"
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.service.List(r.Context(), claims.OrgID, includeInactive, p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	out := make([]couponResponse, len(page.Items))
	for i, c := range page.Items {
		out[i] = toCouponResponse(c)
	}
	httputil.WriteJSON(w, http.StatusOK, pagination.Page[couponResponse]{Items: out, NextCursor: page.NextCursor})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	c, err := h.service.Get(r.Context(), claims.OrgID, chi.URLParam(r, "couponID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toCouponResponse(c))
}

type updateCouponRequest struct {
	Description      string     `json:"description"`
	IsActive         bool       `json:"is_active"`
	ExpiresAt        *time.Time `json:"expires_at"`
	MaxRedemptions   *int       `json:"max_redemptions"`
	MaxDiscountCents *int       `json:"max_discount_cents"`
	MinPurchaseCents int        `json:"min_purchase_cents"`
	MaxPerUser       *int       `json:"max_per_user"`
	CourseIDs        []string   `json:"course_ids"`
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req updateCouponRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	c, err := h.service.Update(r.Context(), claims.OrgID, chi.URLParam(r, "couponID"), CouponUpdate{
		Description: req.Description, IsActive: req.IsActive, ExpiresAt: req.ExpiresAt,
		MaxRedemptions: req.MaxRedemptions, MaxDiscountCents: req.MaxDiscountCents,
		MinPurchaseCents: req.MinPurchaseCents, MaxPerUser: perUserOrDefault(req.MaxPerUser), CourseIDs: req.CourseIDs,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toCouponResponse(c))
}

func (h *Handler) Deactivate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.service.Deactivate(r.Context(), claims.OrgID, chi.URLParam(r, "couponID")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
