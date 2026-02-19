package convert

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aaronjacobs/o11y-migrator/internal/model"
)

// AlertResult holds the converted check rule and any warnings.
type AlertResult struct {
	Rule     model.Dash0CheckRule
	Warnings []string
}

// KibanaAlertToDash0 converts a Kibana alert rule to a Dash0 check rule.
func KibanaAlertToDash0(rule model.KibanaAlertRule) (*AlertResult, error) {
	var params model.KibanaAlertParams
	if err := json.Unmarshal(rule.Params, &params); err != nil {
		return nil, fmt.Errorf("parsing alert params: %w", err)
	}

	switch rule.RuleTypeID {
	case ".es-query":
		return convertESQueryRule(rule, params)
	case ".index-threshold":
		return convertIndexThresholdRule(rule, params)
	case "observability.rules.custom_threshold":
		return convertCustomThresholdRule(rule, params)
	default:
		return nil, fmt.Errorf("unsupported rule type: %s", rule.RuleTypeID)
	}
}

func convertESQueryRule(rule model.KibanaAlertRule, params model.KibanaAlertParams) (*AlertResult, error) {
	var warnings []string
	ctx := ContextAlert

	window := fmt.Sprintf("%d%s", params.TimeWindowSize, params.TimeWindowUnit)
	forDuration := window // match window for immediate firing

	// Parse ES query or KQL filter to extract label matchers
	filters := make(map[string]string)
	if params.FilterKuery != "" {
		f, w := KQLToLabelMatchers(params.FilterKuery, ctx)
		filters = f
		warnings = append(warnings, w...)
	} else if params.ESQuery != "" {
		f, w := parseESQueryToFilters(params.ESQuery, ctx)
		for k, v := range f {
			filters[k] = v
		}
		warnings = append(warnings, w...)
	}

	// Build group-by clause
	var groupBy []string
	if params.TermField != "" {
		label, w := MapFieldKibanaToDash0(params.TermField)
		if w != "" {
			warnings = append(warnings, w)
		}
		groupBy = append(groupBy, label)
	}

	// Build the PromQL expression
	var expression string
	switch params.AggType {
	case "avg", "average":
		expression = DurationHistogram(0.50, groupBy, ctx, window)
	case "p95":
		expression = DurationHistogram(0.95, groupBy, ctx, window)
	case "p99":
		expression = DurationHistogram(0.99, groupBy, ctx, window)
	default: // count
		expression = SpanRate(groupBy, filters, ctx, window)
	}

	// Add comparator and threshold
	if len(params.Threshold) > 0 {
		comp := mapComparator(params.ThresholdComparator)
		if params.ThresholdComparator == "between" && len(params.Threshold) >= 2 {
			expression = fmt.Sprintf("(%s > %.0f) or (%s < %.0f)", expression, params.Threshold[1], expression, params.Threshold[0])
		} else if params.ThresholdComparator == "notBetween" && len(params.Threshold) >= 2 {
			expression = fmt.Sprintf("(%s > %.0f) and (%s < %.0f)", expression, params.Threshold[0], expression, params.Threshold[1])
		} else {
			expression = fmt.Sprintf("%s %s %.0f", expression, comp, params.Threshold[0])
		}
	}

	// Map tags to labels
	labels := mapTags(rule.Tags)
	labels["source"] = "kibana-migration"

	checkRule := model.Dash0CheckRule{
		Name:       rule.Name,
		Expression: expression,
		Interval:   rule.Schedule.Interval,
		For:        forDuration,
		Labels:     labels,
		Annotations: map[string]string{
			"summary":     fmt.Sprintf("Migrated from Kibana rule: %s", rule.Name),
			"description": fmt.Sprintf("Original rule type: %s. Original ID: %s.", rule.RuleTypeID, rule.ID),
		},
	}

	return &AlertResult{Rule: checkRule, Warnings: warnings}, nil
}

func convertIndexThresholdRule(rule model.KibanaAlertRule, params model.KibanaAlertParams) (*AlertResult, error) {
	var warnings []string
	ctx := ContextAlert

	window := fmt.Sprintf("%d%s", params.TimeWindowSize, params.TimeWindowUnit)

	// Build expression based on aggType
	var expression string
	switch params.AggType {
	case "count":
		expression = SpanRate(nil, nil, ctx, window)
	case "avg":
		expression = DurationHistogram(0.50, nil, ctx, window)
	case "p95":
		expression = DurationHistogram(0.95, nil, ctx, window)
	case "p99":
		expression = DurationHistogram(0.99, nil, ctx, window)
	default:
		expression = SpanRate(nil, nil, ctx, window)
		warnings = append(warnings, fmt.Sprintf("unsupported aggType %q, using count", params.AggType))
	}

	// Add threshold
	if len(params.Threshold) > 0 {
		comp := mapComparator(params.ThresholdComparator)
		expression = fmt.Sprintf("%s %s %.0f", expression, comp, params.Threshold[0])
	}

	labels := mapTags(rule.Tags)
	labels["source"] = "kibana-migration"

	checkRule := model.Dash0CheckRule{
		Name:       rule.Name,
		Expression: expression,
		Interval:   rule.Schedule.Interval,
		For:        window,
		Labels:     labels,
		Annotations: map[string]string{
			"summary":     fmt.Sprintf("Migrated from Kibana rule: %s", rule.Name),
			"description": fmt.Sprintf("Original rule type: %s. Original ID: %s.", rule.RuleTypeID, rule.ID),
		},
	}

	return &AlertResult{Rule: checkRule, Warnings: warnings}, nil
}

func convertCustomThresholdRule(rule model.KibanaAlertRule, params model.KibanaAlertParams) (*AlertResult, error) {
	var warnings []string
	ctx := ContextAlert

	// Custom threshold rules use the first criterion
	if len(params.Criteria) == 0 {
		return nil, fmt.Errorf("custom_threshold rule has no criteria")
	}

	criterion := params.Criteria[0]
	window := fmt.Sprintf("%d%s", criterion.TimeSize, criterion.TimeUnit)

	var expression string
	if len(criterion.Metrics) > 0 {
		metric := criterion.Metrics[0]
		switch metric.AggType {
		case "count":
			expression = SpanRate(nil, nil, ctx, window)
		case "avg":
			expression = DurationHistogram(0.50, nil, ctx, window)
		case "p95":
			expression = DurationHistogram(0.95, nil, ctx, window)
		case "p99":
			expression = DurationHistogram(0.99, nil, ctx, window)
		default:
			expression = SpanRate(nil, nil, ctx, window)
			warnings = append(warnings, fmt.Sprintf("unsupported metric aggType %q", metric.AggType))
		}
	}

	if len(criterion.Threshold) > 0 {
		comp := mapComparator(criterion.Comparator)
		expression = fmt.Sprintf("%s %s %.0f", expression, comp, criterion.Threshold[0])
	}

	labels := mapTags(rule.Tags)
	labels["source"] = "kibana-migration"

	checkRule := model.Dash0CheckRule{
		Name:       rule.Name,
		Expression: expression,
		Interval:   rule.Schedule.Interval,
		For:        window,
		Labels:     labels,
		Annotations: map[string]string{
			"summary":     fmt.Sprintf("Migrated from Kibana rule: %s", rule.Name),
			"description": fmt.Sprintf("Original rule type: %s. Original ID: %s.", rule.RuleTypeID, rule.ID),
		},
	}

	return &AlertResult{Rule: checkRule, Warnings: warnings}, nil
}

// parseESQueryToFilters converts a simplified ES query DSL to PromQL label matchers.
func parseESQueryToFilters(esQuery string, ctx PromQLContext) (map[string]string, []string) {
	filters := make(map[string]string)
	var warnings []string

	var query map[string]interface{}
	if err := json.Unmarshal([]byte(esQuery), &query); err != nil {
		warnings = append(warnings, fmt.Sprintf("could not parse ES query: %v", err))
		return filters, warnings
	}

	// Handle match queries
	if match, ok := query["match"].(map[string]interface{}); ok {
		for field, val := range match {
			value := fmt.Sprintf("%v", val)
			label, w := MapFieldKibanaToDash0(field)
			if w != "" {
				warnings = append(warnings, w)
			}
			// Handle event.outcome
			if field == "event.outcome" {
				if mapped, ok := ECSStatusToDash0Alert[value]; ok {
					filters["otel_span_status_code"] = mapped
					continue
				}
			}
			filters[label] = value
		}
	}

	// Handle bool queries
	if boolQ, ok := query["bool"].(map[string]interface{}); ok {
		if must, ok := boolQ["must"].([]interface{}); ok {
			for _, clause := range must {
				if matchClause, ok := clause.(map[string]interface{}); ok {
					if match, ok := matchClause["match"].(map[string]interface{}); ok {
						for field, val := range match {
							value := fmt.Sprintf("%v", val)
							label, w := MapFieldKibanaToDash0(field)
							if w != "" {
								warnings = append(warnings, w)
							}
							if field == "event.outcome" {
								if mapped, ok := ECSStatusToDash0Alert[value]; ok {
									filters["otel_span_status_code"] = mapped
									continue
								}
							}
							filters[label] = value
						}
					}
				}
			}
		}
	}

	return filters, warnings
}

// mapComparator converts a Kibana comparator to PromQL operator.
func mapComparator(comp string) string {
	if mapped, ok := KibanaComparatorToPromQL[comp]; ok {
		return mapped
	}
	return ">" // default
}

// mapTags converts Kibana tags to Dash0 labels.
func mapTags(tags []string) map[string]string {
	labels := make(map[string]string)
	for _, tag := range tags {
		lower := strings.ToLower(tag)
		switch lower {
		case "critical", "warning", "info":
			labels["severity"] = lower
		default:
			labels[strings.ReplaceAll(lower, " ", "_")] = "true"
		}
	}
	if _, hasSeverity := labels["severity"]; !hasSeverity {
		labels["severity"] = "warning" // default
	}
	return labels
}
