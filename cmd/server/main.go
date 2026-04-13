package main

import (
	"log"
	"net/http"
	"soccer-manager/internal/config"
	"soccer-manager/internal/db"
	"soccer-manager/internal/handler"
	"soccer-manager/internal/middleware"
	"soccer-manager/internal/repository"
	"soccer-manager/internal/service"
)

func main() {
	// load configuration
	cfg := config.Load()

	// setup database
	database := db.Connect(cfg.DatabaseURL)
	defer database.Close()

	db.RunMigrations(database)

	// create respoitories
	userRepo := repository.NewUserRepository(database)
	teamRepo := repository.NewTeamRepository(database)
	playerRepo := repository.NewPlayerRepository(database)
	transferRepo := repository.NewTransferRepository(database)

	// create services
	authService := service.NewAuthService(database, userRepo, teamRepo, playerRepo, cfg.JWTSecret)
	teamService := service.NewTeamService(teamRepo, playerRepo)
	playerService := service.NewPlayerService(playerRepo, teamRepo)
	transferService := service.NewTransferService(database, transferRepo, playerRepo, teamRepo)

	// create handlers
	authHandler := handler.NewAuthHandler(authService)
	teamHandler := handler.NewTeamHandler(teamService)
	playerHandler := handler.NewPlayerHandler(playerService)
	transferHandler := handler.NewTransferHandler(transferService)

	// create router
	mux := http.NewServeMux()

	// create auth middleware
	authMW := middleware.NewAuthMiddleware(cfg.JWTSecret)

	// Register public routes.
	mux.HandleFunc("POST /api/auth/signup", authHandler.Signup)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)

	// Register protected routes.
	// Add authmiddleware to all routes that require authentication.
	mux.Handle("GET /api/teams/my", authMW.Wrap(http.HandlerFunc(teamHandler.GetMyTeam)))
	mux.Handle("PUT /api/teams/my", authMW.Wrap(http.HandlerFunc(teamHandler.UpdateMyTeam)))

	mux.Handle("GET /api/players/{id}", authMW.Wrap(http.HandlerFunc(playerHandler.GetPlayer)))
	mux.Handle("PUT /api/players/{id}", authMW.Wrap(http.HandlerFunc(playerHandler.UpdatePlayer)))

	mux.Handle("GET  /api/transfers", authMW.Wrap(http.HandlerFunc(transferHandler.GetTransfers)))
	mux.Handle("POST /api/transfers", authMW.Wrap(http.HandlerFunc(transferHandler.ListPlayerForTransfer)))
	mux.Handle("POST /api/transfers/{id}/buy", authMW.Wrap(http.HandlerFunc(transferHandler.BuyPlayer)))

	// Register global middleware.
	// I18nMiddleware wraps the entire mux so every handler can call GetLang(r).
	root := middleware.I18nMiddleware(mux)

	// Start the server.
	log.Printf("Soccer Manager API listening on %s", cfg.ServerAddr)
	if err := http.ListenAndServe(cfg.ServerAddr, root); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
