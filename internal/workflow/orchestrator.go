package workflow

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/aaronjacobs/o11y-migrator/internal/model"
)

// EventChannel is used to stream migration progress events.
type EventChannel chan model.MigrationEvent

type pendingJob struct {
	job *model.MigrationJob
	ch  EventChannel
}

// Orchestrator manages migration jobs and emits progress events.
type Orchestrator struct {
	dashboardWF *DashboardWorkflow
	alertWF     *AlertWorkflow
	jobs        sync.Map // jobID → *model.MigrationJob
	channels    sync.Map // jobID → EventChannel
	pending     sync.Map // jobID → *pendingJob (awaiting subscriber)
}

func NewOrchestrator(dw *DashboardWorkflow, aw *AlertWorkflow) *Orchestrator {
	return &Orchestrator{
		dashboardWF: dw,
		alertWF:     aw,
	}
}

// StartJob creates a migration job and returns the job ID.
// Execution is deferred until Subscribe is called, so the SSE client
// is connected before any events are emitted.
func (o *Orchestrator) StartJob(_ context.Context, req model.MigrateRequest) string {
	jobID := generateID()
	ch := make(EventChannel, 100)

	var items []model.MigrationItem
	for _, id := range req.DashboardIDs {
		items = append(items, model.MigrationItem{
			ID:           id, // Use source ID so frontend can match
			SourceID:     id,
			ResourceType: "dashboard",
			Status:       model.ItemPending,
		})
	}
	for _, id := range req.AlertIDs {
		items = append(items, model.MigrationItem{
			ID:           id, // Use source ID so frontend can match
			SourceID:     id,
			ResourceType: "alert",
			Status:       model.ItemPending,
		})
	}

	job := &model.MigrationJob{
		ID:        jobID,
		Direction: req.Direction,
		Items:     items,
		Status:    model.JobRunning,
	}

	o.jobs.Store(jobID, job)
	o.channels.Store(jobID, ch)
	o.pending.Store(jobID, &pendingJob{job: job, ch: ch})

	return jobID
}

// Subscribe returns the event channel for a job.
// On first call, it kicks off job execution using the provided context
// (typically the SSE request context, which stays alive while the client is connected).
func (o *Orchestrator) Subscribe(ctx context.Context, jobID string) (EventChannel, bool) {
	val, ok := o.channels.Load(jobID)
	if !ok {
		return nil, false
	}

	// Start execution on first subscribe — use the SSE request context
	// which stays alive for the duration of the stream connection.
	if pj, loaded := o.pending.LoadAndDelete(jobID); loaded {
		p := pj.(*pendingJob)
		go o.executeJob(ctx, p.job, p.ch)
	}

	return val.(EventChannel), true
}

// GetJob returns the current state of a migration job.
func (o *Orchestrator) GetJob(jobID string) (*model.MigrationJob, bool) {
	val, ok := o.jobs.Load(jobID)
	if !ok {
		return nil, false
	}
	return val.(*model.MigrationJob), true
}

func (o *Orchestrator) executeJob(ctx context.Context, job *model.MigrationJob, ch EventChannel) {
	defer close(ch)
	log.Printf("Job %s: Execution started (%d items)", job.ID, len(job.Items))

	succeeded, warned, failed := 0, 0, 0

	for i := range job.Items {
		item := &job.Items[i]
		log.Printf("Job %s: Processing item %s (%s)", job.ID, item.ID, item.ResourceType)

		// Emit item_start
		ch <- model.MigrationEvent{
			EventType: "item_start",
			ItemID:    item.ID,
			Name:      item.Name,
			Type:      item.ResourceType,
			Step:      "converting",
		}

		item.Status = model.ItemRunning
		item.Step = "converting"

		var destID string
		var warnings []string
		var err error

		switch item.ResourceType {
		case "dashboard":
			if job.Direction == model.Dash0ToKibana {
				destID, warnings, err = o.dashboardWF.MigrateDash0ToKibana(ctx, item.SourceID, ch, item.ID)
			} else {
				destID, warnings, err = o.dashboardWF.MigrateKibanaToDash0(ctx, item.SourceID, ch, item.ID)
			}
		case "alert":
			if job.Direction == model.Dash0ToKibana {
				destID, warnings, err = o.alertWF.MigrateDash0ToKibana(ctx, item.SourceID, ch, item.ID)
			} else {
				destID, warnings, err = o.alertWF.MigrateKibanaToDash0(ctx, item.SourceID, ch, item.ID)
			}
		}

		if err != nil {
			log.Printf("Job %s: Item %s FAILED: %v", job.ID, item.ID, err)
			item.Status = model.ItemError
			item.Error = err.Error()
			failed++
			ch <- model.MigrationEvent{
				EventType: "item_complete",
				ItemID:    item.ID,
				Status:    model.ItemError,
				Message:   err.Error(),
			}
		} else if len(warnings) > 0 {
			log.Printf("Job %s: Item %s WARNING destID=%s warnings=%v", job.ID, item.ID, destID, warnings)
			item.Status = model.ItemWarning
			item.DestID = destID
			item.Warnings = warnings
			warned++
			ch <- model.MigrationEvent{
				EventType: "item_complete",
				ItemID:    item.ID,
				Status:    model.ItemWarning,
				DestID:    destID,
				Warnings:  warnings,
			}
		} else {
			log.Printf("Job %s: Item %s SUCCESS destID=%s", job.ID, item.ID, destID)
			item.Status = model.ItemSuccess
			item.DestID = destID
			succeeded++
			ch <- model.MigrationEvent{
				EventType: "item_complete",
				ItemID:    item.ID,
				Status:    model.ItemSuccess,
				DestID:    destID,
			}
		}
	}

	job.Status = model.JobComplete

	ch <- model.MigrationEvent{
		EventType: "job_complete",
		Total:     len(job.Items),
		Succeeded: succeeded,
		WarnCount: warned,
		Failed:    failed,
	}
}

var idCounter int64

func generateID() string {
	idCounter++
	return fmt.Sprintf("mig-%04d", idCounter)
}
