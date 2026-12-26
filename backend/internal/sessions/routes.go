package sessions

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/payments"
)

type Router struct {
	handler *Handler
	Service *Service
	groups  *groups.Service
}

func New(pool *pgxpool.Pool, cal CalendarProjector, providers *payments.Registry, cfg *config.Config, groupsSvc *groups.Service) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, cal, providers, cfg)
	return &Router{handler: &Handler{service: service}, Service: service, groups: groupsSvc}
}

func (rt *Router) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	manageBooking := authz.RequirePermission(authzSvc, PermissionManageBooking)

	r.Get("/api/session-booking/config", rt.handler.GetConfig)

	hostSessions := authz.RequirePermission(authzSvc, PermissionHostSessions)
	r.With(hostSessions).Get("/api/session-booking/availability/me", rt.handler.GetMyAvailability)
	r.With(hostSessions).Put("/api/session-booking/availability/me", rt.handler.ReplaceMyAvailability)
	r.With(hostSessions).Post("/api/session-booking/availability/me/exceptions", rt.handler.AddException)
	r.With(hostSessions).Delete("/api/session-booking/availability/me/exceptions/{exceptionID}", rt.handler.DeleteException)

	r.Get("/api/mentors/{mentorID}/slots", rt.handler.GetSlots)

	r.Post("/api/mentor-sessions", rt.handler.Book)
	r.Get("/api/mentor-sessions", rt.handler.ListSessions)
	r.Get("/api/mentor-sessions/{sessionID}", rt.handler.GetSession)
	r.Post("/api/mentor-sessions/{sessionID}/cancel", rt.handler.Cancel)
	r.Post("/api/mentor-sessions/{sessionID}/reschedule", rt.handler.Reschedule)
	r.Post("/api/mentor-sessions/{sessionID}/meeting-link/retry", rt.handler.RetryLink)
	r.Post("/api/mentor-sessions/{sessionID}/outcome", rt.handler.SetOutcome)
	r.Post("/api/mentor-sessions/{sessionID}/feedback", rt.handler.SubmitFeedback)
	r.Put("/api/mentor-sessions/{sessionID}/notes", rt.handler.SaveNotes)

	r.Get("/api/session-booking/mentees/{studentID}", rt.handler.GetMenteeProgress)

	r.Get("/api/session-booking/credits", rt.handler.GetCredits)
	r.Get("/api/session-booking/packs", rt.handler.ListPacks)
	r.Post("/api/session-booking/packs/{packID}/checkout", rt.handler.BuyPack)

	r.With(authz.RequirePermission(authzSvc, PermissionManageRefunds)).
		Post("/api/session-booking/purchases/{purchaseID}/refund", rt.handler.RefundPack)

	r.Group(func(r chi.Router) {
		r.Use(manageBooking)
		r.Patch("/api/session-booking/config", rt.handler.UpdateConfig)
		r.Post("/api/session-booking/packs", rt.handler.SavePack)
		r.Patch("/api/session-booking/packs/{packID}", rt.handler.SavePack)
		r.Delete("/api/session-booking/packs/{packID}", rt.handler.DeletePack)
		r.Post("/api/session-booking/credits/grant", rt.handler.GrantCredits)
		r.Post("/api/session-booking/credits/payment", rt.handler.RecordPayment)
		r.With(rt.groups.RequireAccess(groups.LevelMentor)).Post("/api/groups/{groupID}/sessions", rt.handler.BookForGroup)
	})
}
