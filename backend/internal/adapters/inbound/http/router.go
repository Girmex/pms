package httpadapter

import (
	"net/http"

	_ "pms-backend/docs"
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/adapters/inbound/http/routes"
	"pms-backend/internal/config"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"go.uber.org/zap"
)

// handleHealth godoc
// @Summary      Health check
// @Tags         System
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /health [get]
func handleHealth(w http.ResponseWriter, r *http.Request) {
	respond.WriteSuccess(w, "OK", map[string]string{"status": "healthy"})
}

func NewRouter(
	cfg *config.Config,
	h *handlers.Handlers,
	tokens ports.TokenService,
	users ports.UserRepository,
	settings ports.SettingsRepository,
	log ...*zap.Logger,
) http.Handler {
	var zapLog *zap.Logger
	if len(log) > 0 && log[0] != nil {
		zapLog = log[0]
	} else {
		zapLog = zap.L()
	}
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(appmw.ZapLogger(zapLog))
	r.Use(appmw.ZapRecoverer(zapLog))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.FrontendURL, "http://localhost:3000", "http://127.0.0.1:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/api/health", handleHealth)

	if cfg.SwaggerEnabled {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	fileServer := http.StripPrefix("/uploads/", http.FileServer(http.Dir(cfg.UploadDir)))
	r.Handle("/uploads/*", fileServer)

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/login", h.Login)
		r.Post("/auth/forgot-password", h.ForgotPassword)
		r.Post("/auth/reset-password", h.ResetPassword)
		r.Get("/auth/activate/{id}", h.ActivateUser)
		r.Post("/auth/logout", h.Logout)
		r.Get("/settings/public", h.GetPublicSettings)
		r.Get("/languages/public", h.GetLanguages)
		r.Post("/public/quote", h.CreatePublicQuote)
		r.Post("/public/contact", h.SubmitPublicContact)
		r.Get("/public/boq/{token}", h.GetPublicBOQ)
		r.Post("/public/boq/{token}/respond", h.RespondPublicBOQ)
		r.Get("/public/boq/{token}/pdf", h.DownloadPublicBOQPDF)

		routes.RegisterAuthRoutes(r, h, tokens, users, settings)

		r.Group(func(r chi.Router) {
			r.Use(appmw.Authenticate(tokens, users, settings))
			r.Get("/ws", h.ServeWebSocket)

			routes.RegisterUserRoutes(r, h, settings)
			routes.RegisterProjectRoutes(r, h, settings)
			routes.RegisterTaskRoutes(r, h, settings)
			routes.RegisterTimesheetRoutes(r, h)
			routes.RegisterGanttCalendarRoutes(r, h, settings)
			routes.RegisterAttendanceRoutes(r, h)
			routes.RegisterLeaveRoutes(r, h)
			routes.RegisterLeadRoutes(r, h, settings)
			routes.RegisterProductTaxRoutes(r, h)
			routes.RegisterEstimateRoutes(r, h, settings)
			routes.RegisterInvoiceRoutes(r, h, settings)
			routes.RegisterExpenseRoutes(r, h, settings)
			routes.RegisterMeetingRoutes(r, h, settings)
			routes.RegisterChatRoutes(r, h, settings)
			routes.RegisterCollabRoutes(r, h, settings)
			routes.RegisterNotificationRoutes(r, h)
			routes.RegisterBroadcastRoutes(r, h)
			routes.RegisterReportRoutes(r, h, settings)
			routes.RegisterSettingsRoutes(r, h, settings)
			routes.RegisterLanguageRoutes(r, h, settings)
			routes.RegisterContactMessageRoutes(r, h, settings)
		})
	})

	return r
}
