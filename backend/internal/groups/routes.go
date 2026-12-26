package groups

import (
	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/authz"
)

const groupPath = "/api/groups/{" + URLParamGroup + "}"

func (h *Handler) Mount(r chi.Router, authzSvc *authz.Service) {
	manage := authz.RequirePermission(authzSvc, PermManage)
	member := h.svc.RequireAccess(LevelMember)
	mentor := h.svc.RequireAccess(LevelMentor)
	head := h.svc.RequireAccess(LevelHead)
	manager := h.svc.RequireAccess(LevelManager)

	r.Get("/api/groups", h.List)
	r.Get("/api/my/groups", h.ListMine)
	r.With(manage).Post("/api/groups", h.Create)

	r.With(member).Get(groupPath, h.Get)
	r.With(member).Get(groupPath+"/members", h.ListMembers)

	r.With(mentor).Post(groupPath+"/members", h.AddMembers)
	r.With(mentor).Get(groupPath+"/waitlist", h.ListWaitlist)
	r.With(mentor).Delete(groupPath+"/members/{userID}", h.RemoveMember)

	r.With(head).Patch(groupPath, h.Update)
	r.With(head).Post(groupPath+"/image", h.UploadImage)
	r.With(head).Delete(groupPath+"/image", h.DeleteImage)
	r.With(head).Put(groupPath+"/members/{userID}/role", h.SetMemberRole)
	r.With(head).Get(groupPath+"/mentors", h.ListMentors)
	r.With(head).Post(groupPath+"/mentors", h.AddMentor)
	r.With(head).Delete(groupPath+"/mentors/{userID}", h.RemoveMentor)

	r.With(manage, manager).Put(groupPath+"/parent", h.Move)
	r.With(manage, manager).Post(groupPath+"/archive", h.Archive)
	r.With(manage, manager).Post(groupPath+"/restore", h.Restore)
}
