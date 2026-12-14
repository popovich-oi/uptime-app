package main

import (
	"log"
	"net/http"
	"time"

	"uptime-app/backend/internal/auth"
	"uptime-app/backend/internal/config"
	authcontroller "uptime-app/backend/internal/controllers/auth"
	monitorcontroller "uptime-app/backend/internal/controllers/monitor"
	"uptime-app/backend/internal/database"
	"uptime-app/backend/internal/httpapi"
	"uptime-app/backend/internal/monitoring"
)

// @title Uptime API
// @version 1.0
// @description HTTP API for user authentication and uptime monitors.
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.Load()
	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 bytes")
	}
	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("close database: %v", err)
		}
	}()
	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}
	service := auth.NewService(db, cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL)
	mux := http.NewServeMux()
	authcontroller.NewController(service, cfg).RegisterRoutes(mux)
	monitorcontroller.NewController(service, db).RegisterRoutes(mux)
	go monitoring.Run(db)
	log.Printf("Server listening on %s", cfg.HTTPAddr)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.CORS(mux, cfg.CORSAllowedOrigin), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}
