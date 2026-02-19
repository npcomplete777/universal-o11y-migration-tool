package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aaronjacobs/o11y-migrator/config"
	"github.com/aaronjacobs/o11y-migrator/internal/api"
	mcpclient "github.com/aaronjacobs/o11y-migrator/internal/mcp"
	"github.com/aaronjacobs/o11y-migrator/internal/workflow"
)

func main() {
	cfg := config.Load()

	log.Printf("O11y Migrator starting on port %s", cfg.Port)
	log.Printf("Kibana MCP: %s", cfg.KibanaMCPBinary)
	log.Printf("Dash0 MCP: %s", cfg.Dash0MCPBinary)

	// Initialize MCP clients
	var kibanaClient *mcpclient.KibanaClient
	var dash0Client *mcpclient.Dash0Client

	kibanaMCP, err := mcpclient.NewClient(cfg.KibanaMCPBinary, cfg.KibanaEnv())
	if err != nil {
		log.Printf("WARNING: Could not start Kibana MCP: %v (running in mock mode)", err)
	} else {
		kibanaClient = mcpclient.NewKibanaClient(kibanaMCP)
		defer kibanaMCP.Close()
	}

	dash0MCP, err := mcpclient.NewClient(cfg.Dash0MCPBinary, cfg.Dash0Env())
	if err != nil {
		log.Printf("WARNING: Could not start Dash0 MCP: %v (running in mock mode)", err)
	} else {
		dash0Client = mcpclient.NewDash0Client(dash0MCP)
		defer dash0MCP.Close()
	}

	// Build workflows and orchestrator
	dashboardWF := workflow.NewDashboardWorkflow(kibanaClient, dash0Client)
	alertWF := workflow.NewAlertWorkflow(kibanaClient, dash0Client)
	orchestrator := workflow.NewOrchestrator(dashboardWF, alertWF)

	// Setup HTTP server
	mux := http.NewServeMux()
	handler := api.NewHandler(orchestrator, dashboardWF, alertWF, kibanaClient, dash0Client)
	handler.RegisterRoutes(mux)

	// Apply middleware
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      api.Recovery(api.Logger(api.CORS(mux))),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0, // SSE needs no write timeout
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()

	log.Printf("Server listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}
