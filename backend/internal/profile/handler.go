package profile

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	service *Service
	pool    *pgxpool.Pool
	perms   *authz.Service
}

func newHandler(svc *Service, pool *pgxpool.Pool) *Handler {
	return &Handler{service: svc, pool: pool}
}

const permViewMemberProfile = "admin.manage_members"

func (h *Handler) HandleGetMyProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	prof, err := h.service.GetMyProfile(r.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "Profile not found.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load profile.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, prof)
}

func (h *Handler) HandleGetMyOverview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	overview, err := h.service.GetMyOverview(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		slog.Error("profile: get overview", "error", err, "user_id", claims.UserID)
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load profile overview.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, overview)
}

func (h *Handler) HandleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	var input UpdateProfileInput
	if !httputil.DecodeJSON(w, r, &input) {
		return
	}

	prof, err := h.service.UpdateProfile(r.Context(), claims.UserID, input)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			httputil.WriteError(w, http.StatusConflict, "Display name is already taken.")
			return
		}
		if errors.Is(err, ErrFieldLocked) {
			httputil.WriteError(w, http.StatusForbidden, "Your name is locked by your group administrator.")
			return
		}
		var invalid *ValidationError
		if errors.As(err, &invalid) {
			httputil.WriteError(w, http.StatusUnprocessableEntity, invalid.Message)
			return
		}
		slog.Error("profile: update", "user", claims.UserID, "err", err)
		httputil.WriteError(w, http.StatusInternalServerError, "We couldn't save your profile. Please try again.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, prof)
}

func (h *Handler) HandleUploadAvatar(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAvatarBytes+1)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		httputil.WriteMultipartParseError(w, err, "Avatar must be under 5 MB.")
		return
	}

	file, header, err := r.FormFile("avatar")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Avatar file is required.")
		return
	}
	defer file.Close()

	avatarURL, err := h.service.UploadAvatar(r.Context(), claims.UserID, file, header.Size)
	if err != nil {
		msg := err.Error()
		switch {
		case containsStr(msg, "under 5 MB"):
			httputil.WriteError(w, http.StatusRequestEntityTooLarge, "Avatar must be under 5 MB.")
		case containsStr(msg, "only JPEG, PNG, and WebP"):
			httputil.WriteError(w, http.StatusUnsupportedMediaType, "Only JPEG, PNG, and WebP avatars are supported.")
		default:
			slog.Error("profile: upload avatar", "error", err, "user_id", claims.UserID)
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to upload avatar.")
		}
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"avatar_url": avatarURL})
}

func (h *Handler) HandleDeleteAvatar(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	if err := h.service.DeleteAvatar(r.Context(), claims.UserID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to remove avatar.")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) HandleGetMySkills(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	skills, err := h.service.repo.GetSkills(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load skills.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"skills": skills})
}

func (h *Handler) HandleAddSkill(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	var input AddSkillInput
	if !httputil.DecodeJSON(w, r, &input) {
		return
	}

	skill, err := h.service.AddSkill(r.Context(), claims.UserID, input)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			httputil.WriteError(w, http.StatusConflict, "Skill already in your profile.")
			return
		}
		httputil.WriteError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, skill)
}

func (h *Handler) HandleRemoveSkill(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	skillID := chi.URLParam(r, "skillID")
	if skillID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "Skill ID is required.")
		return
	}

	if err := h.service.RemoveSkill(r.Context(), claims.UserID, skillID); err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "Skill not found.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to remove skill.")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) HandleGetUserProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	targetUserID := chi.URLParam(r, "userID")
	if targetUserID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "User ID is required.")
		return
	}
	if _, err := uuid.Parse(targetUserID); err != nil {
		httputil.WriteError(w, http.StatusNotFound, "User not found.")
		return
	}

	canViewMembers, err := h.perms.HasPermission(r.Context(), claims.UserID, claims.OrgID, permViewMemberProfile)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load profile.")
		return
	}

	prof, err := h.service.GetUserProfile(
		r.Context(),
		claims.UserID,
		canViewMembers,
		claims.OrgID,
		targetUserID,
	)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			httputil.WriteError(w, http.StatusForbidden, "Access denied.")
			return
		}
		if errors.Is(err, ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "User not found.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load profile.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, prof)
}

func (h *Handler) HandleGetPublicProfile(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		httputil.WriteError(w, http.StatusBadRequest, "Slug is required.")
		return
	}

	prof, err := h.service.GetPublicProfile(r.Context(), slug)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "Profile not found.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load profile.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, prof)
}

func containsStr(s, substr string) bool {
	return strings.Contains(s, substr)
}
