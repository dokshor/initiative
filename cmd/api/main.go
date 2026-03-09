package main

import (
	"fmt"
	"log"

	"github.com/dokshor/initiative/internal/adapter/inbound/httpserver"
	"github.com/dokshor/initiative/internal/adapter/outbound/dummyjson"
	"github.com/dokshor/initiative/internal/core/service"
)

func main() {
	// --- Outbound adapters ---
	cfg := dummyjson.DefaultConfig()
	userRepository := dummyjson.NewUserRepository(cfg)
	todoRepository := dummyjson.NewTodoRepository(cfg)

	// --- Core service ---
	dashboardSvc := service.NewDashboardService(userRepository, todoRepository)

	// --- Inbound adapter ---
	router := httpserver.NewRouter(dashboardSvc)

	addr := ":8080"
	fmt.Printf("Dashboard API listening on http://localhost%s\n", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}
