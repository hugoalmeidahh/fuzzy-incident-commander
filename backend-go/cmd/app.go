package main

import (
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/account"
	"incident-commander/internal/modules/audit"
	"incident-commander/internal/modules/auth"
	"incident-commander/internal/modules/comment"
	"incident-commander/internal/modules/incident"
	"incident-commander/internal/modules/user"
	"incident-commander/pkg/config"
	"incident-commander/pkg/database"
	pkgJWT "incident-commander/pkg/jwt"
)

type App struct {
	config          *config.Config
	router          *chi.Mux
	db              *sqlx.DB
	jwtService      *pkgJWT.JWTService
	authService     auth.AuthService
	userService     user.UserService
	accountService  account.AccountService
	incidentService incident.IncidentService
	commentService  comment.CommentService
	auditService    audit.AuditService
}

func NewApp() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	app := &App{
		config: cfg,
	}

	if err := app.setupDatabase(); err != nil {
		return nil, err
	}

	if err := app.setupServices(); err != nil {
		return nil, err
	}

	app.setupRouter()

	log.Info().
		Str("environment", cfg.Environment).
		Str("port", cfg.ServerPort).
		Msg("Application initialized")

	return app, nil
}

func (app *App) setupDatabase() error {
	dbConfig := database.Config{
		Host:     app.config.DatabaseHost,
		Port:     app.config.DatabasePort,
		User:     app.config.DatabaseUser,
		Password: app.config.DatabasePassword,
		Name:     app.config.DatabaseName,
		SSLMode:  app.config.DatabaseSSLMode,
	}

	db, err := database.Connect(dbConfig)
	if err != nil {
		return err
	}

	app.db = db
	return nil
}

func (app *App) setupServices() error {
	userRepo := user.NewUserRepository(app.db)
	accountRepo := account.NewAccountRepository(app.db)
	incidentRepo := incident.NewIncidentRepository(app.db)
	commentRepo := comment.NewCommentRepository(app.db)
	auditRepo := audit.NewAuditRepository(app.db)

	app.accountService = account.NewAccountService(accountRepo)
	app.userService = user.NewUserService(userRepo, app.accountService)
	app.incidentService = incident.NewIncidentService(incidentRepo)
	app.commentService = comment.NewCommentService(commentRepo)
	app.auditService = audit.NewAuditService(auditRepo)

	app.jwtService = pkgJWT.NewJWTService(
		[]byte(app.config.JWTSecret),
		[]byte(app.config.AESKey),
	)

	app.authService = auth.NewAuthService(
		app.jwtService,
		app.userService,
		app.accountService,
	)

	return nil
}

func (app *App) GetRouter() *chi.Mux {
	return app.router
}

func (app *App) GetConfig() *config.Config {
	return app.config
}

func (app *App) GetAuthService() auth.AuthService {
	return app.authService
}

func (app *App) GetJWTService() *pkgJWT.JWTService {
	return app.jwtService
}

func (app *App) GetUserService() user.UserService {
	return app.userService
}

func (app *App) GetAccountService() account.AccountService {
	return app.accountService
}

func (app *App) GetIncidentService() incident.IncidentService {
	return app.incidentService
}

func (app *App) GetCommentService() comment.CommentService {
	return app.commentService
}

func (app *App) GetAuditService() audit.AuditService {
	return app.auditService
}
