package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/aaronjacobs/o11y-migrator/internal/mcp"
	"github.com/aaronjacobs/o11y-migrator/internal/model"
	"github.com/aaronjacobs/o11y-migrator/internal/workflow"
)

// Handler holds all HTTP handlers for the migration API.
type Handler struct {
	orchestrator *workflow.Orchestrator
	dashboardWF  *workflow.DashboardWorkflow
	alertWF      *workflow.AlertWorkflow
	kibana       *mcp.KibanaClient
	dash0        *mcp.Dash0Client
}

func NewHandler(orch *workflow.Orchestrator, dw *workflow.DashboardWorkflow, aw *workflow.AlertWorkflow, kibana *mcp.KibanaClient, dash0 *mcp.Dash0Client) *Handler {
	return &Handler{
		orchestrator: orch,
		dashboardWF:  dw,
		alertWF:      aw,
		kibana:       kibana,
		dash0:        dash0,
	}
}

// RegisterRoutes sets up all API routes on the given mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", h.health)

	// Source endpoints (Kibana → Dash0 direction)
	mux.HandleFunc("GET /api/source/dashboards", h.listSourceDashboards)
	mux.HandleFunc("GET /api/source/dashboards/{id}", h.getSourceDashboard)
	mux.HandleFunc("GET /api/source/dashboards/{id}/preview", h.previewDashboard)
	mux.HandleFunc("GET /api/source/alerts", h.listSourceAlerts)
	mux.HandleFunc("GET /api/source/alerts/{id}", h.getSourceAlert)
	mux.HandleFunc("GET /api/source/alerts/{id}/preview", h.previewAlert)

	// Destination endpoints
	mux.HandleFunc("GET /api/destination/dashboards", h.listDestDashboards)
	mux.HandleFunc("GET /api/destination/alerts", h.listDestAlerts)

	// Migration
	mux.HandleFunc("POST /api/migrate", h.startMigration)
	mux.HandleFunc("GET /api/migrate/{jobId}/stream", h.streamMigration)
	mux.HandleFunc("GET /api/migrate/{jobId}/status", h.migrationStatus)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) listSourceDashboards(w http.ResponseWriter, r *http.Request) {
	if h.kibana == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Kibana MCP not connected"})
		return
	}

	dashboards, err := h.kibana.ListDashboards()
	if err != nil {
		log.Printf("listSourceDashboards error: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, dashboards)
}

func (h *Handler) getSourceDashboard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = id
	// TODO: Fetch full dashboard from Kibana MCP
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "status": "not_implemented"})
}

func (h *Handler) previewDashboard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	preview, err := h.dashboardWF.PreviewKibanaToDash0(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

func (h *Handler) listSourceAlerts(w http.ResponseWriter, r *http.Request) {
	if h.kibana == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Kibana MCP not connected"})
		return
	}

	rules, err := h.kibana.FindRules()
	if err != nil {
		log.Printf("listSourceAlerts error: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Map to the frontend-expected AlertItem shape
	items := make([]map[string]interface{}, 0, len(rules))
	for _, r := range rules {
		items = append(items, map[string]interface{}{
			"id":       r.ID,
			"name":     r.Name,
			"type":     r.RuleTypeID,
			"enabled":  r.Enabled,
			"interval": r.Schedule.Interval,
		})
	}

	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) getSourceAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = id
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "status": "not_implemented"})
}

func (h *Handler) previewAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	preview, err := h.alertWF.PreviewKibanaToDash0(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

func (h *Handler) listDestDashboards(w http.ResponseWriter, r *http.Request) {
	// TODO: List Dash0 dashboards
	writeJSON(w, http.StatusOK, []map[string]interface{}{})
}

func (h *Handler) listDestAlerts(w http.ResponseWriter, r *http.Request) {
	// TODO: List Dash0 check rules
	writeJSON(w, http.StatusOK, []map[string]interface{}{})
}

func (h *Handler) startMigration(w http.ResponseWriter, r *http.Request) {
	var req model.MigrateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if req.Direction == "" {
		req.Direction = model.KibanaToDash0
	}

	log.Printf("Migration: Starting job direction=%s dashboards=%v alerts=%v", req.Direction, req.DashboardIDs, req.AlertIDs)
	jobID := h.orchestrator.StartJob(r.Context(), req)
	log.Printf("Migration: Created job %s (deferred until SSE subscribe)", jobID)
	writeJSON(w, http.StatusAccepted, map[string]string{"jobId": jobID})
}

func (h *Handler) streamMigration(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("jobId")
	log.Printf("SSE: Subscribe request for job %s", jobID)

	ch, ok := h.orchestrator.Subscribe(r.Context(), jobID)
	if !ok {
		log.Printf("SSE: Job %s not found", jobID)
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
		return
	}
	log.Printf("SSE: Subscribed to job %s, streaming events", jobID)

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	// Send initial comment to establish the SSE connection and prevent timeout
	fmt.Fprintf(w, ": connected\n\n")
	flusher.Flush()

	for event := range ch {
		data, err := json.Marshal(event)
		if err != nil {
			log.Printf("SSE: marshal error for job %s: %v", jobID, err)
			continue
		}
		log.Printf("SSE: Sending event %s for job %s (item=%s)", event.EventType, jobID, event.ItemID)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.EventType, string(data))
		flusher.Flush()
	}
	log.Printf("SSE: Stream closed for job %s", jobID)
}

func (h *Handler) migrationStatus(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("jobId")
	job, ok := h.orchestrator.GetJob(jobID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
