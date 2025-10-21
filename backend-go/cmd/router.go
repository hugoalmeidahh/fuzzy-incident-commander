package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog/log"
	httpSwagger "github.com/swaggo/http-swagger"

	"incident-commander/internal/modules/account"
	"incident-commander/internal/modules/auth"
	"incident-commander/internal/modules/comment"
	"incident-commander/internal/modules/incident"
	"incident-commander/internal/modules/user"
	pkgMiddleware "incident-commander/pkg/middleware"
)

func (app *App) setupRouter() {
	r := chi.NewRouter()

	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Recoverer)
	r.Use(pkgMiddleware.Logger)
	r.Use(pkgMiddleware.Recovery)
	r.Use(pkgMiddleware.CORS)

	r.Use(pkgMiddleware.SecurityHeaders)

	r.Get("/", handleRoot)
	r.Get("/health", handleHealth)

	authHandler := auth.NewAuthHandler(app.GetAuthService())
	userHandler := user.NewUserHandler(app.GetUserService())
	accountHandler := account.NewAccountHandler(app.GetAccountService())
	incidentHandler := incident.NewIncidentHandler(app.GetIncidentService())
	commentHandler := comment.NewCommentHandler(app.GetCommentService())

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/", handleAPIRoot)

		r.Route("/auth", func(r chi.Router) {
			r.Use(pkgMiddleware.AuditMiddleware(app.GetAuditService()))
			authHandler.RegisterRoutes(r)
		})

		r.Group(func(r chi.Router) {
			r.Use(pkgMiddleware.JWTAuthMiddleware(app.GetJWTService()))
			r.Use(pkgMiddleware.AuditMiddleware(app.GetAuditService()))

			userHandler.RegisterRoutes(r)

			accountHandler.RegisterRoutes(r)

			incidentHandler.RegisterRoutes(r)

			commentHandler.RegisterRoutes(r)
		})
	})

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	app.router = r
	log.Info().Msg("Router configured successfully")
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"Incident Commander API","version":"1.0.0"}`))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func handleAPIRoot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"Incident Commander API v1","endpoints":["/health","/api/v1"]}`))
}
