package convert

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aaronjacobs/o11y-migrator/internal/model"
)

// DashboardResult holds the converted dashboard and any warnings.
type DashboardResult struct {
	Dashboard model.PersesDashboard
	Warnings  []string
}

// KibanaDashboardToDash0 converts a Kibana dashboard to a Dash0 Perses dashboard.
func KibanaDashboardToDash0(dashboard model.KibanaDashboard) (*DashboardResult, error) {
	var panels []model.KibanaPanel
	if err := json.Unmarshal([]byte(dashboard.Attributes.PanelsJSON), &panels); err != nil {
		return nil, fmt.Errorf("parsing panelsJSON: %w", err)
	}

	var persesPanels []model.PersesPanel
	var warnings []string

	for _, kp := range panels {
		pp, w, err := convertPanel(kp)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("panel %s: %v", kp.PanelIndex, err))
			continue
		}
		persesPanels = append(persesPanels, *pp)
		warnings = append(warnings, w...)
	}

	name := toKebabCase(dashboard.Attributes.Title)

	crd := model.PersesDashboard{
		Kind:     "PersesDashboard",
		Metadata: model.PersesMeta{Name: name},
		Spec: model.PersesDashboardSpec{
			Display:   model.PersesDisplay{Name: dashboard.Attributes.Title},
			Duration:  "1h",
			Panels:    persesPanels,
			Layouts:   []model.PersesLayout{BuildLayout(dashboard.Attributes.Title, persesPanels)},
			Variables: []interface{}{},
		},
	}

	return &DashboardResult{Dashboard: crd, Warnings: warnings}, nil
}

// convertPanel converts a single Kibana Lens panel to a Perses panel.
func convertPanel(kp model.KibanaPanel) (*model.PersesPanel, []string, error) {
	var warnings []string

	// Extract title
	title := kp.Title
	if title == "" {
		title = extractTitle(kp.EmbeddableConfig)
	}
	if title == "" {
		title = fmt.Sprintf("Panel %s", kp.PanelIndex)
	}

	// Determine visualization type
	visType := extractVisType(kp.EmbeddableConfig)
	pluginKind, ok := LensVisTypeToDash0Plugin[visType]
	if !ok {
		pluginKind = "TimeSeriesChart" // default
		warnings = append(warnings, fmt.Sprintf("unknown vis type %q, defaulting to TimeSeriesChart", visType))
	}

	// Extract layer columns for query building
	query, w := buildQueryFromLens(kp.EmbeddableConfig, pluginKind)
	warnings = append(warnings, w...)

	// Build series name format
	seriesNameFormat := buildSeriesNameFormat(kp.EmbeddableConfig)

	// Build plugin spec
	pluginSpec := buildPluginSpec(pluginKind)

	panel := &model.PersesPanel{
		Kind: "Panel",
		Spec: model.PersesPanelSpec{
			Display: model.PersesDisplay{Name: title},
			Plugin:  model.PersesPlugin{Kind: pluginKind, Spec: pluginSpec},
			Queries: []model.PersesQuery{{
				Kind: "TimeSeriesQuery",
				Spec: model.PersesQuerySpec{
					Plugin: model.PersesQueryPlugin{
						Kind: "PrometheusTimeSeriesQuery",
						Spec: model.PersesPromQLQuerySpec{
							Query:            query,
							SeriesNameFormat: seriesNameFormat,
						},
					},
				},
			}},
		},
	}

	return panel, warnings, nil
}

// extractVisType gets the Lens visualization type from embeddableConfig.
func extractVisType(config map[string]interface{}) string {
	if attrs, ok := config["attributes"].(map[string]interface{}); ok {
		if vt, ok := attrs["visualizationType"].(string); ok {
			return vt
		}
	}
	return ""
}

// extractTitle tries to extract a title from embeddableConfig.
func extractTitle(config map[string]interface{}) string {
	if attrs, ok := config["attributes"].(map[string]interface{}); ok {
		if t, ok := attrs["title"].(string); ok && t != "" {
			return t
		}
	}
	if t, ok := config["title"].(string); ok {
		return t
	}
	return ""
}

// buildQueryFromLens analyzes Lens layer columns and builds a PromQL query.
func buildQueryFromLens(config map[string]interface{}, pluginKind string) (string, []string) {
	var warnings []string
	ctx := ContextDashboard

	// Try to extract columns from the Lens state
	columns := extractLensColumns(config)
	if len(columns) == 0 {
		// Fallback: basic span rate
		return SpanRate([]string{"service_name"}, nil, ctx, ""), warnings
	}

	// Analyze columns for operation type and group-by fields
	var opType, sourceField string
	var groupByFields []string
	var filters map[string]string
	var percentileValue float64

	for _, col := range columns {
		op, _ := col["operationType"].(string)
		field, _ := col["sourceField"].(string)

		switch op {
		case "count":
			opType = "count"
		case "average":
			opType = "average"
			sourceField = field
		case "percentile":
			opType = "percentile"
			percentileValue = 0.95
			if params, ok := col["params"].(map[string]interface{}); ok {
				if pv, ok := params["percentile"].(float64); ok {
					percentileValue = pv / 100.0
				}
			}
		case "unique_count":
			opType = "unique_count"
			sourceField = field
		case "terms":
			dash0Label, w := MapFieldKibanaToDash0(field)
			if w != "" {
				warnings = append(warnings, w)
			}
			groupByFields = append(groupByFields, dash0Label)
		case "filters":
			// Extract filter definitions
			opType = "count"
			filters = make(map[string]string)
		}
	}

	// Build the appropriate PromQL
	switch opType {
	case "count":
		if pluginKind == "StatChart" {
			return SpanCount(filters, ctx), warnings
		}
		return SpanRate(groupByFields, filters, ctx, ""), warnings

	case "unique_count":
		label, w := MapFieldKibanaToDash0(sourceField)
		if w != "" {
			warnings = append(warnings, w)
		}
		return UniqueCount(label, nil, ctx), warnings

	case "average":
		return DurationHistogram(0.50, groupByFields, ctx, ""), warnings

	case "percentile":
		return DurationHistogram(percentileValue, groupByFields, ctx, ""), warnings

	default:
		return SpanRate(groupByFields, nil, ctx, ""), warnings
	}
}

// extractLensColumns pulls the column definitions from the Lens datasource state.
func extractLensColumns(config map[string]interface{}) []map[string]interface{} {
	attrs, ok := config["attributes"].(map[string]interface{})
	if !ok {
		return nil
	}

	stateStr, ok := attrs["state"].(string)
	if !ok {
		// state might already be parsed as object
		if stateObj, ok := attrs["state"].(map[string]interface{}); ok {
			return extractColumnsFromState(stateObj)
		}
		return nil
	}

	var state map[string]interface{}
	if err := json.Unmarshal([]byte(stateStr), &state); err != nil {
		return nil
	}
	return extractColumnsFromState(state)
}

func extractColumnsFromState(state map[string]interface{}) []map[string]interface{} {
	ds, ok := state["datasourceStates"].(map[string]interface{})
	if !ok {
		return nil
	}
	fb, ok := ds["formBased"].(map[string]interface{})
	if !ok {
		return nil
	}
	layers, ok := fb["layers"].(map[string]interface{})
	if !ok {
		return nil
	}

	var columns []map[string]interface{}
	for _, layerRaw := range layers {
		layer, ok := layerRaw.(map[string]interface{})
		if !ok {
			continue
		}
		cols, ok := layer["columns"].(map[string]interface{})
		if !ok {
			continue
		}
		for _, colRaw := range cols {
			if col, ok := colRaw.(map[string]interface{}); ok {
				columns = append(columns, col)
			}
		}
	}
	return columns
}

// buildSeriesNameFormat creates a series name template from group-by fields.
func buildSeriesNameFormat(config map[string]interface{}) string {
	columns := extractLensColumns(config)
	for _, col := range columns {
		op, _ := col["operationType"].(string)
		field, _ := col["sourceField"].(string)
		if op == "terms" && field != "" {
			label, _ := MapFieldKibanaToDash0(field)
			return fmt.Sprintf("{{%s}}", label)
		}
	}
	return "{{service_name}}"
}

// buildPluginSpec creates plugin-specific spec for each panel type.
func buildPluginSpec(pluginKind string) map[string]interface{} {
	switch pluginKind {
	case "TimeSeriesChart":
		return map[string]interface{}{
			"legend": map[string]interface{}{"position": "right"},
			"yAxis":  map[string]interface{}{"label": "req/s"},
		}
	case "StatChart":
		return map[string]interface{}{
			"calculation": "last-number",
			"format":      map[string]interface{}{"unit": "decimal", "decimalPlaces": float64(0), "shortValues": true},
			"thresholds":  map[string]interface{}{},
		}
	case "PieChart":
		return map[string]interface{}{
			"calculation": "last-number",
			"format":      map[string]interface{}{"unit": "decimal", "decimalPlaces": float64(0), "shortValues": true},
			"thresholds":  map[string]interface{}{},
		}
	case "TimeSeriesTable":
		return map[string]interface{}{
			"format": map[string]interface{}{"unit": "decimal", "decimalPlaces": float64(2), "shortValues": false},
		}
	case "GaugeChart":
		return map[string]interface{}{
			"calculation": "last-number",
			"format":      map[string]interface{}{"unit": "percent", "decimalPlaces": float64(1)},
			"thresholds":  map[string]interface{}{},
		}
	default:
		return map[string]interface{}{}
	}
}

// toKebabCase converts a title to kebab-case for metadata.name.
func toKebabCase(s string) string {
	s = strings.ToLower(s)
	s = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		if r == ' ' || r == '_' {
			return '-'
		}
		return -1
	}, s)
	// Collapse multiple hyphens
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	return strings.Trim(s, "-")
}
