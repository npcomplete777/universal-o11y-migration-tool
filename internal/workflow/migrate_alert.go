package workflow

import (
	"context"
	"fmt"

	"github.com/aaronjacobs/o11y-migrator/internal/convert"
	"github.com/aaronjacobs/o11y-migrator/internal/mcp"
	"github.com/aaronjacobs/o11y-migrator/internal/model"
)

// AlertWorkflow handles bi-directional alert rule migration.
type AlertWorkflow struct {
	kibana *mcp.KibanaClient
	dash0  *mcp.Dash0Client
}

func NewAlertWorkflow(kibana *mcp.KibanaClient, dash0 *mcp.Dash0Client) *AlertWorkflow {
	return &AlertWorkflow{kibana: kibana, dash0: dash0}
}

// MigrateKibanaToDash0 migrates a Kibana alert rule to a Dash0 check rule.
func (w *AlertWorkflow) MigrateKibanaToDash0(ctx context.Context, ruleID string, ch EventChannel, itemID string) (string, []string, error) {
	// Step 1: Fetch from Kibana
	emitProgress(ch, itemID, "converting", "Fetching rule from Kibana")
	rule, err := w.kibana.GetRule(ruleID)
	if err != nil {
		return "", nil, fmt.Errorf("fetch rule: %w", err)
	}

	// Step 2: Convert
	emitProgress(ch, itemID, "converting", "Converting to Dash0 check rule")
	result, err := convert.KibanaAlertToDash0(*rule)
	if err != nil {
		return "", nil, fmt.Errorf("convert rule: %w", err)
	}

	// Step 3: Create in Dash0
	emitProgress(ch, itemID, "creating", "POST to Dash0 API")
	origin, err := w.dash0.CreateCheckRule(result.Rule)
	if err != nil {
		return "", nil, fmt.Errorf("create check rule: %w", err)
	}

	// Step 4: Verify
	emitProgress(ch, itemID, "verifying", "Verifying check rule in Dash0")
	_, err = w.dash0.GetCheckRule(origin)
	if err != nil {
		return origin, result.Warnings, fmt.Errorf("verification failed: %w", err)
	}

	return origin, result.Warnings, nil
}

// MigrateDash0ToKibana migrates a Dash0 check rule to a Kibana alert rule (reverse migration).
func (w *AlertWorkflow) MigrateDash0ToKibana(ctx context.Context, originOrID string, ch EventChannel, itemID string) (string, []string, error) {
	// Step 1: Fetch from Dash0
	emitProgress(ch, itemID, "converting", "Fetching check rule from Dash0")
	checkRule, err := w.dash0.GetCheckRule(originOrID)
	if err != nil {
		return "", nil, fmt.Errorf("fetch check rule: %w", err)
	}

	// Step 2: Convert
	emitProgress(ch, itemID, "converting", "Converting to Kibana alert rule")
	result, err := convert.Dash0AlertToKibana(*checkRule)
	if err != nil {
		return "", nil, fmt.Errorf("convert check rule: %w", err)
	}

	// Step 3: Create in Kibana
	emitProgress(ch, itemID, "creating", "POST to Kibana API")
	kibanaID, err := w.kibana.CreateRule(result.Rule)
	if err != nil {
		return "", nil, fmt.Errorf("create Kibana rule: %w", err)
	}

	return kibanaID, result.Warnings, nil
}

// PreviewKibanaToDash0 converts an alert rule for preview without writing.
func (w *AlertWorkflow) PreviewKibanaToDash0(ruleID string) (*model.AlertPreviewResult, error) {
	rule, err := w.kibana.GetRule(ruleID)
	if err != nil {
		return nil, err
	}

	result, err := convert.KibanaAlertToDash0(*rule)
	if err != nil {
		return nil, err
	}

	return &model.AlertPreviewResult{
		Source:   *rule,
		Dest:     result.Rule,
		Warnings: result.Warnings,
	}, nil
}
