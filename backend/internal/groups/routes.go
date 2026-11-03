package groups

import (
	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/authz"
)

// groupPath is the URL prefix of every group-scoped route. Routes are
// registered with their full flat path (never r.Route/Mount on this prefix) so
// modules in other packages can add their own /api/groups/{groupID}/… routes
// to the same router without chi's duplicate-mount panic.
const groupPath = "/api/groups/{" + URLParamGroup + "}"

// Mount registers the core group API. The group tree is core structure, so the
// caller must not put it behind a feature flag. Modules (courses, chat,
// sessions, projects) mount their own routes under /api/groups/{groupID}/… and
// guard them with Service.RequireAccess.
//
//   - groups.manage: create, edit, move, archive, image, mentors, roles
//   - mentor or above on the group: roster add/remove
//   - member or above: read the group and its roster
func (h *Handler) Mount(r chi.Router, authzSvc *authz.Service) {
	manage := authz.RequirePermission(authzSvc, PermManage)
	member := h.svc.RequireAccess(LevelMember)
	mentor := h.svc.RequireAccess(LevelMentor)
	manager := h.svc.RequireAccess(LevelManager)

	r.Get("/api/groups", h.List)
	r.Get("/api/my/groups", h.ListMine)
	r.With(manage).Post("/api/groups", h.Create)

	r.With(member).Get(groupPath, h.Get)
	r.With(member).Get(groupPath+"/members", h.ListMembers)

	r.With(mentor).Post(groupPath+"/members", h.AddMembers)
	r.With(mentor).Delete(groupPath+"/members/{userID}", h.RemoveMember)

	r.With(manage, manager).Patch(groupPath, h.Update)
	r.With(manage, manager).Put(groupPath+"/parent", h.Move)
	r.With(manage, manager).Post(groupPath+"/archive", h.Archive)
	r.With(manage, manager).Post(groupPath+"/image", h.UploadImage)
	r.With(manage, manager).Delete(groupPath+"/image", h.DeleteImage)
	r.With(manage, manager).Put(groupPath+"/members/{userID}/role", h.SetMemberRole)
	r.With(manage, manager).Get(groupPath+"/mentors", h.ListMentors)
	r.With(manage, manager).Post(groupPath+"/mentors", h.AddMentor)
	r.With(manage, manager).Delete(groupPath+"/mentors/{userID}", h.RemoveMentor)
}
