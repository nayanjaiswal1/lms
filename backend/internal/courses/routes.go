package courses

import (
	"github.com/go-chi/chi/v5"
	"github.com/mindforge/backend/internal/authz"
)

func (h *Handler) RegisterRoutes(r chi.Router) {
	create := authz.RequirePermission(h.authzSvc, PermissionCreate)
	r.With(create).Post("/api/courses", h.CreateCourse)
	r.With(create).Post("/api/courses/{courseID}/fork", h.ForkCourse)
	r.With(authz.RequirePermission(h.authzSvc, PermissionPublish)).Post("/api/courses/{courseID}/publish", h.PublishCourse)
	r.With(authz.RequirePermission(h.authzSvc, PermissionDelete)).Delete("/api/courses/{courseID}", h.DeleteCourse)
	r.With(authz.RequirePermission(h.authzSvc, PermissionDelete)).Post("/api/courses/{courseID}/restore", h.RestoreCourse)

	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(h.authzSvc, PermissionEdit))

		r.Patch("/api/courses/{courseID}", h.UpdateCourse)

		r.Post("/api/courses/{courseID}/sections", h.CreateSection)
		r.Put("/api/courses/{courseID}/sections/order", h.ReorderSections)
		r.Patch("/api/sections/{sectionID}", h.UpdateSection)
		r.Delete("/api/sections/{sectionID}", h.DeleteSection)

		r.Post("/api/sections/{sectionID}/modules", h.CreateModule)
		r.Put("/api/sections/{sectionID}/modules/order", h.ReorderModules)
		r.Patch("/api/modules/{moduleID}", h.UpdateModule)
		r.Patch("/api/modules/{moduleID}/lab-required", h.UpdateModuleLabRequired)
		r.Put("/api/modules/{moduleID}/lab", h.SetNotesModuleLab)
		r.Delete("/api/modules/{moduleID}", h.DeleteModule)
		r.Put("/api/modules/{moduleID}/translations/{locale}", h.PutModuleTranslation)
		r.Delete("/api/modules/{moduleID}/translations/{locale}", h.DeleteModuleTranslation)

		r.Post("/api/modules/{moduleID}/video/uploads", h.StartVideoUpload)
		r.Post("/api/modules/{moduleID}/video/uploads/{uploadID}/complete", h.CompleteVideoUpload)
		r.Get("/api/modules/{moduleID}/video/manage", h.ManageVideo)
		r.Put("/api/modules/{moduleID}/video/captions/{language}", h.PutCaption)
		r.Delete("/api/modules/{moduleID}/video/captions/{language}", h.DeleteCaption)

		r.Put("/api/courses/{courseID}/revision-content", h.PutRevisionContent)
		r.Get("/api/courses/{courseID}/geo-rules", h.GetGeoRules)
		r.Put("/api/courses/{courseID}/geo-rules", h.PutGeoRules)
		r.Get("/api/courses/{courseID}/access-rules", h.GetAccessRules)
		r.Put("/api/courses/{courseID}/access-rules", h.PutAccessRules)
		r.Get("/api/courses/{courseID}/seo", h.GetSEO)
		r.Put("/api/courses/{courseID}/seo", h.PutSEO)
		r.Post("/api/courses/{courseID}/lessons/import", h.ImportLessons)

		r.Post("/api/upload", h.UploadAsset)
		r.Post("/api/upload/course-asset", h.GetUploadURL)

		r.Post("/api/bundles", h.CreateBundle)
		r.Patch("/api/bundles/{bundleID}", h.UpdateBundle)
		r.Delete("/api/bundles/{bundleID}", h.DeleteBundle)
		r.Put("/api/bundles/{bundleID}/courses", h.SetBundleCourses)
	})

	r.With(authz.RequireAnyPermission(h.authzSvc, PermissionEdit, "mentoring.view_students")).
		Get("/api/courses/{courseID}/progress", h.GetAllProgress)

	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(h.authzSvc, PermissionManageRefunds))
		r.Post("/api/courses/{courseID}/purchases/{purchaseID}/refund", h.RefundPurchase)
	})

	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(h.authzSvc, PermissionViewAnalytics))
		r.Use(h.userRateLimit("analytics", h.cfg.AnalyticsRateLimitMax, h.cfg.AnalyticsRateLimitWindow))
		r.Get("/api/courses/{courseID}/analytics", h.CourseAnalytics)
		r.Get("/api/courses/{courseID}/analytics/questions", h.CourseHardQuestions)
		r.Get("/api/courses/{courseID}/analytics/students", h.CourseStudentRisk)
		r.Get("/api/courses/{courseID}/analytics/lessons", h.CourseLessonHelpfulness)
		r.Get("/api/courses/{courseID}/analytics/videos", h.CourseVideoDropOff)
		r.Get("/api/analytics/courses", h.OrgCourseAnalytics)
		r.Get("/api/analytics/courses/export.csv", h.ExportCourseAnalytics)
		r.Get("/api/analytics/enrollment-trend", h.OrgEnrollmentTrend)
	})

	r.Get("/api/courses", h.ListCourses)
	r.Get("/api/courses/next-topic", h.GetNextTopic)
	r.Get("/api/courses/by-slug/{slug}", h.GetCourseBySlug)
	r.Get("/api/courses/{courseID}", h.GetCourse)
	r.Get("/api/courses/{courseID}/related", h.RelatedCourses)
	r.Get("/api/courses/{courseID}/revision-content", h.GetRevisionContent)
	r.Get("/api/courses/{courseID}/output-questions", h.GetOutputQuestions)
	r.Post("/api/courses/{courseID}/enroll", h.Enroll)
	r.Post("/api/courses/{courseID}/checkout", h.StartCheckout)
	r.Get("/api/courses/{courseID}/purchase-status", h.PurchaseStatus)
	r.Get("/api/courses/{courseID}/purchases/{purchaseID}/receipt", h.GetReceipt)
	r.Post("/api/courses/{courseID}/coupon/preview", h.PreviewCoupon)
	r.Get("/api/wishlist", h.GetWishlist)
	r.Put("/api/wishlist", h.SetWishlist)
	r.Get("/api/enrollments/me", h.MyEnrollments)
	r.Put("/api/courses/{courseID}/archive", h.ArchiveEnrollment)
	r.Delete("/api/courses/{courseID}/enrollment", h.Unenroll)
	r.Post("/api/courses/{courseID}/reviews", h.SubmitReview)
	r.Get("/api/courses/{courseID}/reviews/me", h.GetMyReview)
	r.Get("/api/modules/{moduleID}", h.GetModuleContent)
	r.Get("/api/modules/{moduleID}/video", h.GetLessonVideo)
	r.Get("/api/modules/{moduleID}/video/captions/{language}", h.GetCaption)
	r.Post("/api/modules/{moduleID}/watch", h.RecordWatch)
	r.Get("/api/modules/{moduleID}/translations", h.ListModuleTranslations)
	r.Patch("/api/modules/{moduleID}/progress", h.UpdateProgress)
	r.Post("/api/modules/{moduleID}/check-attempts", h.RecordCheckAttempt)
	r.Get("/api/modules/{moduleID}/check-attempts/me", h.GetMyCheckProgress)
	r.Post("/api/modules/{moduleID}/reflection", h.SubmitReflection)
	r.Get("/api/modules/{moduleID}/reflection/me", h.GetMyReflection)
	r.Put("/api/modules/{moduleID}/notes", h.SaveLessonNote)
	r.Delete("/api/modules/{moduleID}/notes", h.DeleteLessonNote)
	r.Get("/api/modules/{moduleID}/notes/me", h.GetMyLessonNote)
	r.Get("/api/courses/{courseID}/progress/me", h.GetMyProgress)
	r.Get("/api/bundles", h.ListBundles)
	r.Get("/api/bundles/by-slug/{slug}", h.GetBundleBySlug)
	r.Post("/api/bundles/{bundleID}/enroll", h.EnrollInBundle)
	r.Post("/api/courses/{courseID}/anon-progress/migrate", h.MigrateAnonProgress)
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/public/courses", h.ListPublicCourses)
	r.Get("/api/public/courses/{slug}/tree", h.GetPublicCourseTree)
	r.Get("/api/public/courses/{slug}/seo", h.GetPublicSEO)
	r.Get("/api/public/courses/{slug}/modules/{moduleID}/translations", h.ListPublicModuleTranslations)
}
