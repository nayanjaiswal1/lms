package mentoring

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/coupons"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/tickets"
)

type Router struct {
	handler *Handler
	Service *Service
}

func New(pool *pgxpool.Pool, ticketsRepo *tickets.Repo, providers *payments.Registry, couponsSvc *coupons.Service, coursesRepo *courses.Repo, packs PackConfirmer, authzSvc *authz.Service, cfg *config.Config) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, ticketsRepo, providers, couponsSvc, coursesRepo, packs, cfg)
	return &Router{
		handler: &Handler{service: service, authzSvc: authzSvc},
		Service: service,
	}
}

func (rt *Router) RegisterPublicRoutes(r chi.Router) {
	r.Post("/api/payments/webhooks/{provider}", rt.handler.Webhook)
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	claimTickets := authz.RequirePermission(rt.handler.authzSvc, PermissionClaimTickets)
	assignTickets := authz.RequirePermission(rt.handler.authzSvc, PermissionAssignTickets)
	manageReports := authz.RequirePermission(rt.handler.authzSvc, PermissionManageReports)
	verifyMentors := authz.RequirePermission(rt.handler.authzSvc, PermissionVerifyMentors)

	r.Post("/api/mentor-tickets/request", rt.handler.RequestMentor)

	r.Group(func(r chi.Router) {
		r.Use(claimTickets)
		r.Post("/api/mentor-tickets/{ticketID}/claim", rt.handler.ClaimTicket)
	})

	r.Group(func(r chi.Router) {
		r.Use(assignTickets)
		r.Post("/api/mentor-tickets/{ticketID}/assign", rt.handler.AssignTicket)
	})

	r.Post("/api/mentor-tickets/{ticketID}/close", rt.handler.CloseTicket)

	r.Post("/api/mentor-tickets/{ticketID}/change-request", rt.handler.RequestMentorChange)

	r.Group(func(r chi.Router) {
		r.Use(assignTickets)
		r.Get("/api/mentor-change-requests", rt.handler.ListChangeRequests)
		r.Post("/api/mentor-change-requests/{requestID}/approve", rt.handler.ApproveChangeRequest)
		r.Post("/api/mentor-change-requests/{requestID}/deny", rt.handler.DenyChangeRequest)

		r.Get("/api/mentor-tickets/{ticketID}/change-requests", rt.handler.ListTicketChangeRequests)
	})

	r.Get("/api/mentors", rt.handler.ListMentorDirectory)
	r.Get("/api/mentors/{mentorID}/profile", rt.handler.GetMentorProfile)
	r.Post("/api/mentors/{mentorID}/report", rt.handler.ReportMentor)

	r.Group(func(r chi.Router) {
		r.Use(verifyMentors)
		r.Patch("/api/mentors/{mentorID}/verify", rt.handler.VerifyMentor)
	})

	r.Post("/api/mentor-conversations", rt.handler.CreateOrGetConversation)
	r.Get("/api/mentor-conversations", rt.handler.ListMyConversations)
	r.Get("/api/mentor-conversations/{conversationID}/messages", rt.handler.ListConversationMessages)
	r.Post("/api/mentor-conversations/{conversationID}/messages", rt.handler.SendConversationMessage)

	r.Group(func(r chi.Router) {
		r.Use(manageReports)
		r.Get("/api/mentor-tickets/{ticketID}/reports", rt.handler.ListTicketReports)
		r.Get("/api/mentor-reports", rt.handler.ListReports)
		r.Patch("/api/mentor-reports/{reportID}", rt.handler.ResolveReport)
	})
}
