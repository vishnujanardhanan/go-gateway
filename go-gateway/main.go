package main

import (
	"log"
	"net/http"

	"go-gateway/config"
	"go-gateway/handlers"
	"go-gateway/middleware"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg := config.Load()

	if cfg.TenantID == "" || cfg.GatewayClientID == "" {
		log.Fatal("AZURE_TENANT_ID and GATEWAY_CLIENT_ID environment variables are required")
	}

	// Initialize components
	validator := middleware.NewGatewayValidator(cfg.TenantID, cfg.GatewayClientID)
	lambdaProxy := handlers.NewLambdaProxy(cfg)
	healthChecker := handlers.NewHealthChecker()

	// Create router
	router := mux.NewRouter()

	// ALB Health Checks (NO AUTH - Public endpoints)
	router.HandleFunc("/health", healthChecker.HealthHandler).Methods("GET")
	router.HandleFunc("/ready", healthChecker.ReadyHandler).Methods("GET")

	// API Routes (WITH AUTH)
	api := router.PathPrefix("/").Subrouter()
	api.Use(validator.AuthMiddleware)
	api.HandleFunc("/{path:.*}", lambdaProxy.ForwardToLambda)

	// Start server (HTTP only - ALB handles HTTPS)
	log.Printf("🚀 API Gateway starting on port %s", cfg.Port)
	log.Printf("🔐 Tenant ID: %s", cfg.TenantID)
	log.Printf("📡 AWS Lambda: %s", cfg.AWSLambda.FunctionURL)
	log.Printf("☁️  Azure Function: %s", cfg.AzureLambda.FunctionURL)

	log.Fatal(http.ListenAndServe(":"+cfg.Port, router))
}
