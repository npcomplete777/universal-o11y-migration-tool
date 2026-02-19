package convert

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/aaronjacobs/o11y-migrator/internal/model"
)

// ReverseDashboardResult holds the Kibana dashboard and any warnings.
type ReverseDashboardResult struct {
	Dashboard model.KibanaDashboard
	PanelsJSON string
	Warnings   []string
}

// Dash0DashboardToKibana converts a Perses dashboard to a Kibana dashboard structure.
func Dash0DashboardToKibana(dashboard model.PersesDashboard) (*ReverseDashboardResult, error) {
	var kibanaPanels []model.KibanaPanel
	var warnings []string

	for i, panel := range dashboard.Spec.Panels {
		kp, w := convertPanelToKibana(panel, i)
		kibanaPanels = append(kibanaPanels, kp)
		warnings = append(warnings, w...)
	}

	panelsJSON, err := json.Marshal(kibanaPanels)
	if err != nil {
		return nil, fmt.Errorf("marshaling panels JSON: %w", err)
	}

	result := &ReverseDashboardResult{
		Dashboard: model.KibanaDashboard{
			Attributes: model.KibanaDashboardAttrs{
				Title:      dashboard.Spec.Display.Name,
				PanelsJSON: string(panelsJSON),
			},
		},
		PanelsJSON: string(panelsJSON),
		Warnings:   warnings,
	}

	return result, nil
}

// convertPanelToKibana converts a single Perses panel to a Kibana panel.
func convertPanelToKibana(panel model.PersesPanel, index int) (model.KibanaPanel, []string) {
	var warnings []string

	// Map plugin kind back to Lens vis type
	visType := Dash0PluginToLensVisType[panel.Spec.Plugin.Kind]
	if visType == "" {
		visType = "lnsXY"
		warnings = append(warnings, fmt.Sprintf("unknown plugin kind %q, defaulting to lnsXY", panel.Spec.Plugin.Kind))
	}

	// Extract the PromQL query
	var promql string
	if len(panel.Spec.Queries) > 0 {
		promql = panel.Spec.Queries[0].Spec.Plugin.Spec.Query
	}

	// Analyze PromQL to determine Lens column definitions
	lensColumns := promqlToLensColumns(promql)

	// Position on grid
	gridData := model.KibanaGridData{
		X: (index % 2) * 24,
		Y: (index / 2) * 15,
		W: 24,
		H: 15,
		I: fmt.Sprintf("panel_%d", index),
	}

	kp := model.KibanaPanel{
		Type:       "lens",
		GridData:   gridData,
		PanelIndex: fmt.Sprintf("%d", index),
		Title:      panel.Spec.Display.Name,
		EmbeddableConfig: map[string]interface{}{
			"attributes": map[string]interface{}{
				"title":             panel.Spec.Display.Name,
				"visualizationType": visType,
				"state": map[string]interface{}{
					"datasourceStates": map[string]interface{}{
						"formBased": map[string]interface{}{
							"layers": map[string]interface{}{
								"layer_0": map[string]interface{}{
									"columns": lensColumns,
								},
							},
						},
					},
				},
			},
		},
	}

	return kp, warnings
}

// promqlToLensColumns analyzes a PromQL query and produces Lens column definitions.
func promqlToLensColumns(promql string) map[string]interface{} {
	columns := make(map[string]interface{})
	colIdx := 0

	// Detect operation type from PromQL patterns
	if strings.Contains(promql, "histogram_quantile") {
		// Percentile query
		percentile := extractPercentile(promql)
		columns[fmt.Sprintf("col_%d", colIdx)] = map[string]interface{}{
			"operationType": "percentile",
			"sourceField":   "transaction.duration.us",
			"params":        map[string]interface{}{"percentile": percentile * 100},
		}
		colIdx++
	} else if strings.Contains(promql, "count(count by") {
		// Unique count
		label := extractInnerGroupBy(promql)
		esField, _ := MapFieldDash0ToKibana(label)
		columns[fmt.Sprintf("col_%d", colIdx)] = map[string]interface{}{
			"operationType": "unique_count",
			"sourceField":   esField,
		}
		colIdx++
	} else if strings.Contains(promql, "rate(") || strings.Contains(promql, "increase(") {
		columns[fmt.Sprintf("col_%d", colIdx)] = map[string]interface{}{
			"operationType": "count",
		}
		colIdx++
	}

	// Extract group-by labels
	groupByLabels := extractGroupBy(promql)
	for _, label := range groupByLabels {
		if label == "le" {
			continue // skip histogram bucket label
		}
		esField, _ := MapFieldDash0ToKibana(label)
		columns[fmt.Sprintf("col_%d", colIdx)] = map[string]interface{}{
			"operationType": "terms",
			"sourceField":   esField,
		}
		colIdx++
	}

	return columns
}

// extractGroupBy pulls group-by labels from "sum by (label1, label2) (...)".
var groupByRegex = regexp.MustCompile(`by\s*\(([^)]+)\)`)

func extractGroupBy(promql string) []string {
	matches := groupByRegex.FindStringSubmatch(promql)
	if len(matches) < 2 {
		return nil
	}
	parts := strings.Split(matches[1], ",")
	var labels []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			labels = append(labels, p)
		}
	}
	return labels
}

// extractInnerGroupBy gets the label from "count(count by (label) (...))".
func extractInnerGroupBy(promql string) string {
	labels := extractGroupBy(promql)
	if len(labels) > 0 {
		return labels[0]
	}
	return "service_name"
}

// extractPercentile gets the quantile value from histogram_quantile(0.99, ...).
var percentileRegex = regexp.MustCompile(`histogram_quantile\(([\d.]+)`)

func extractPercentile(promql string) float64 {
	matches := percentileRegex.FindStringSubmatch(promql)
	if len(matches) < 2 {
		return 0.95
	}
	var val float64
	fmt.Sscanf(matches[1], "%f", &val)
	return val
}
