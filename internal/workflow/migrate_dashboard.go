package workflow

import (
	"context"
	"fmt"

	"github.com/aaronjacobs/o11y-migrator/internal/convert"
	"github.com/aaronjacobs/o11y-migrator/internal/mcp"
	"github.com/aaronjacobs/o11y-migrator/internal/model"
)

// DashboardWorkflow handles bi-directional dashboard migration.
type DashboardWorkflow struct {
	kibana *mcp.KibanaClient
	dash0  *mcp.Dash0Client
}

func NewDashboardWorkflow(kibana *mcp.KibanaClient, dash0 *mcp.Dash0Client) *DashboardWorkflow {
	return &DashboardWorkflow{kibana: kibana, dash0: dash0}
}

// MigrateKibanaToDash0 migrates a Kibana dashboard to Dash0.
// Implements the create→update→verify workaround.
func (w *DashboardWorkflow) MigrateKibanaToDash0(ctx context.Context, dashboardID string, ch EventChannel, itemID string) (string, []string, error) {
	// Step 1: Fetch from Kibana
	emitProgress(ch, itemID, "converting", "Fetching from Kibana")
	dashboard, err := w.kibana.GetDashboard(dashboardID)
	if err != nil {
		return "", nil, fmt.Errorf("fetch dashboard: %w", err)
	}

	// Step 2: Convert
	emitProgress(ch, itemID, "converting", "Converting Lens panels to Perses CRD")
	result, err := convert.KibanaDashboardToDash0(*dashboard)
	if err != nil {
		return "", nil, fmt.Errorf("convert dashboard: %w", err)
	}

	// Step 3: Create in Dash0 (layouts will be silently dropped)
	emitProgress(ch, itemID, "creating", "POST to Dash0 API")
	origin, err := w.dash0.CreateDashboard(result.Dashboard)
	if err != nil {
		return "", nil, fmt.Errorf("create dashboard: %w", err)
	}

	// Step 4: Update to persist layouts (create→update workaround)
	emitProgress(ch, itemID, "updating", "Persisting layouts (create→update workaround)")
	if err := w.dash0.UpdateDashboard(origin, result.Dashboard); err != nil {
		return "", nil, fmt.Errorf("update dashboard (layouts not persisted): %w", err)
	}

	// Step 5: Verify
	emitProgress(ch, itemID, "verifying", "Verifying dashboard in Dash0")
	verified, err := w.dash0.GetDashboard(origin)
	if err != nil {
		return origin, result.Warnings, fmt.Errorf("verification failed: %w", err)
	}
	if len(verified.Spec.Layouts) == 0 {
		return origin, result.Warnings, fmt.Errorf("verification failed: layouts missing after update")
	}

	return origin, result.Warnings, nil
}

// MigrateDash0ToKibana migrates a Dash0 dashboard to Kibana (reverse migration).
func (w *DashboardWorkflow) MigrateDash0ToKibana(ctx context.Context, originOrID string, ch EventChannel, itemID string) (string, []string, error) {
	// Step 1: Fetch from Dash0
	emitProgress(ch, itemID, "converting", "Fetching from Dash0")
	dashboard, err := w.dash0.GetDashboard(originOrID)
	if err != nil {
		return "", nil, fmt.Errorf("fetch dashboard: %w", err)
	}

	// Step 2: Convert to Kibana format
	emitProgress(ch, itemID, "converting", "Converting Perses panels to Kibana Lens")
	result, err := convert.Dash0DashboardToKibana(*dashboard)
	if err != nil {
		return "", nil, fmt.Errorf("convert dashboard: %w", err)
	}

	// Step 3: Create in Kibana
	emitProgress(ch, itemID, "creating", "POST to Kibana API")
	attrs := map[string]interface{}{
		"title":      result.Dashboard.Attributes.Title,
		"panelsJSON": result.PanelsJSON,
	}
	kibanaID, err := w.kibana.CreateDashboard(attrs, nil)
	if err != nil {
		return "", nil, fmt.Errorf("create dashboard in Kibana: %w", err)
	}

	return kibanaID, result.Warnings, nil
}

// PreviewKibanaToDash0 converts without writing, for preview mode.
func (w *DashboardWorkflow) PreviewKibanaToDash0(dashboardID string) (*model.PreviewResult, error) {
	dashboard, err := w.kibana.GetDashboard(dashboardID)
	if err != nil {
		return nil, err
	}

	result, err := convert.KibanaDashboardToDash0(*dashboard)
	if err != nil {
		return nil, err
	}

	// Build preview from result
	preview := &model.PreviewResult{
		Source: model.PreviewSource{
			Title:      dashboard.Attributes.Title,
			DataViews:  len(dashboard.References),
		},
		Destination: model.PreviewDestination{
			Title:      result.Dashboard.Spec.Display.Name,
			PanelCount: len(result.Dashboard.Spec.Panels),
			Layouts:    len(result.Dashboard.Spec.Layouts),
		},
	}

	// Build source panel previews
	for i, p := range result.Dashboard.Spec.Panels {
		var query string
		if len(p.Spec.Queries) > 0 {
			query = p.Spec.Queries[0].Spec.Plugin.Spec.Query
		}
		preview.Destination.Panels = append(preview.Destination.Panels, model.PreviewDestPanel{
			Index: i,
			Type:  p.Spec.Plugin.Kind,
			Label: p.Spec.Display.Name,
			Query: query,
		})
	}

	// Add warnings
	for _, w := range result.Warnings {
		preview.Source.Warnings = append(preview.Source.Warnings, model.PreviewWarning{
			Message: w,
		})
	}

	preview.Source.PanelCount = preview.Destination.PanelCount

	return preview, nil
}

func emitProgress(ch EventChannel, itemID, step, detail string) {
	if ch != nil {
		ch <- model.MigrationEvent{
			EventType: "item_progress",
			ItemID:    itemID,
			Step:      step,
			Detail:    detail,
		}
	}
}
