package convert

import (
	"fmt"
	"strings"
)

// PromQLContext determines metric selector syntax.
type PromQLContext int

const (
	ContextDashboard PromQLContext = iota // Uses __name__ selector, title-case status
	ContextAlert                          // Uses otel_metric_name selector, UPPERCASE status
)

// metricSelector returns the correct selector syntax for the context.
func metricSelector(metric string, ctx PromQLContext) string {
	switch ctx {
	case ContextAlert:
		return fmt.Sprintf(`{%s="%s"}`, AlertMetricSelector, metric)
	default:
		return fmt.Sprintf(`{%s="%s"}`, DashboardMetricSelector, metric)
	}
}

// metricSelectorWithLabels adds label matchers to the metric selector.
func metricSelectorWithLabels(metric string, labels map[string]string, ctx PromQLContext) string {
	selectorKey := DashboardMetricSelector
	if ctx == ContextAlert {
		selectorKey = AlertMetricSelector
	}
	parts := []string{fmt.Sprintf(`%s="%s"`, selectorKey, metric)}
	for k, v := range labels {
		parts = append(parts, fmt.Sprintf(`%s="%s"`, k, v))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// SpanRate builds a rate query for span counts.
// Dashboard: sum by (groupBy) (rate({__name__="dash0.spans", ...}[$__rate_interval]))
// Alert:     sum by (groupBy) (increase({otel_metric_name="dash0.spans", ...}[window]))
func SpanRate(groupBy []string, filters map[string]string, ctx PromQLContext, window string) string {
	sel := buildSelector(MetricSpans, filters, ctx)
	if ctx == ContextAlert {
		return wrapAgg("sum", groupBy, fmt.Sprintf("increase(%s[%s])", sel, window))
	}
	return wrapAgg("sum", groupBy, fmt.Sprintf("rate(%s[$__rate_interval])", sel))
}

// SpanCount builds a count query (StatChart style: rate * 3600 for hourly).
func SpanCount(filters map[string]string, ctx PromQLContext) string {
	sel := buildSelector(MetricSpans, filters, ctx)
	return fmt.Sprintf("sum(rate(%s[$__rate_interval])) * 3600", sel)
}

// UniqueCount builds a count of distinct values for a label.
func UniqueCount(label string, filters map[string]string, ctx PromQLContext) string {
	sel := buildSelector(MetricSpans, filters, ctx)
	return fmt.Sprintf("count(count by (%s) (%s))", label, sel)
}

// DurationHistogram builds a histogram_quantile query for latency.
func DurationHistogram(quantile float64, groupBy []string, ctx PromQLContext, window string) string {
	if ctx == ContextAlert {
		sel := buildSelector(MetricSpansDuration, nil, ctx)
		groups := appendLE(groupBy)
		inner := fmt.Sprintf("rate(%s[%s])", sel, window)
		return fmt.Sprintf("histogram_quantile(%.2f, %s) * 1000", quantile, wrapAgg("sum", groups, inner))
	}
	// Dashboard uses bare metric name for buckets
	groups := appendLE(groupBy)
	inner := fmt.Sprintf("rate(%s[$__rate_interval])", MetricSpansBucket)
	return fmt.Sprintf("histogram_quantile(%.2f, %s) * 1000", quantile, wrapAgg("sum", groups, inner))
}

// LogRate builds a rate query for log counts.
func LogRate(groupBy []string, filters map[string]string, ctx PromQLContext) string {
	sel := buildSelector(MetricLogs, filters, ctx)
	return wrapAgg("sum", groupBy, fmt.Sprintf("rate(%s[$__rate_interval])", sel))
}

// StatusBreakdown builds a query grouped by otel_span_status_code.
func StatusBreakdown(ctx PromQLContext) string {
	sel := buildSelector(MetricSpans, nil, ctx)
	return wrapAgg("sum", []string{"otel_span_status_code"}, fmt.Sprintf("rate(%s[$__rate_interval])", sel))
}

// HTTPStatusBreakdown builds a query grouped by http_response_status_code.
func HTTPStatusBreakdown(ctx PromQLContext) string {
	filters := map[string]string{"http_response_status_code": `!=""`}
	sel := buildSelectorRaw(MetricSpans, filters, ctx)
	return wrapAgg("sum", []string{"http_response_status_code"}, fmt.Sprintf("rate(%s[$__rate_interval])", sel))
}

// buildSelector creates a metric selector with label matchers (quoted values).
func buildSelector(metric string, filters map[string]string, ctx PromQLContext) string {
	selectorKey := DashboardMetricSelector
	if ctx == ContextAlert {
		selectorKey = AlertMetricSelector
	}
	parts := []string{fmt.Sprintf(`%s="%s"`, selectorKey, metric)}
	for k, v := range filters {
		parts = append(parts, fmt.Sprintf(`%s="%s"`, k, v))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// buildSelectorRaw allows raw label matchers like !=, =~.
func buildSelectorRaw(metric string, filters map[string]string, ctx PromQLContext) string {
	selectorKey := DashboardMetricSelector
	if ctx == ContextAlert {
		selectorKey = AlertMetricSelector
	}
	parts := []string{fmt.Sprintf(`%s="%s"`, selectorKey, metric)}
	for k, v := range filters {
		// If value starts with != or =~ or !~, treat as raw operator
		if strings.HasPrefix(v, "!=") || strings.HasPrefix(v, "=~") || strings.HasPrefix(v, "!~") {
			parts = append(parts, fmt.Sprintf(`%s%s`, k, v))
		} else {
			parts = append(parts, fmt.Sprintf(`%s="%s"`, k, v))
		}
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// wrapAgg wraps an inner expression with an aggregation and optional grouping.
func wrapAgg(aggFunc string, groupBy []string, inner string) string {
	if len(groupBy) == 0 {
		return fmt.Sprintf("%s(%s)", aggFunc, inner)
	}
	return fmt.Sprintf("%s by (%s) (%s)", aggFunc, strings.Join(groupBy, ", "), inner)
}

// appendLE adds "le" to groupBy for histogram_quantile.
func appendLE(groupBy []string) []string {
	result := make([]string, len(groupBy))
	copy(result, groupBy)
	return append(result, "le")
}

// KQLToLabelMatchers parses simple KQL filter expressions into PromQL label matchers.
// Handles: field: "value", NOT field: "value", field: prefix*
func KQLToLabelMatchers(kql string, ctx PromQLContext) (map[string]string, []string) {
	labels := make(map[string]string)
	var warnings []string

	if kql == "" {
		return labels, warnings
	}

	// Split on AND
	parts := strings.Split(kql, " AND ")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		negated := false
		if strings.HasPrefix(part, "NOT ") {
			negated = true
			part = strings.TrimPrefix(part, "NOT ")
			part = strings.TrimSpace(part)
		}

		// Parse field: value
		colonIdx := strings.Index(part, ":")
		if colonIdx < 0 {
			warnings = append(warnings, fmt.Sprintf("unparseable KQL fragment: %s", part))
			continue
		}

		field := strings.TrimSpace(part[:colonIdx])
		value := strings.TrimSpace(part[colonIdx+1:])
		value = strings.Trim(value, `"'`)

		// Handle event.outcome specially (ECS → OTel)
		if field == "event.outcome" {
			var statusMap map[string]string
			if ctx == ContextAlert {
				statusMap = ECSStatusToDash0Alert
			} else {
				statusMap = ECSStatusToDash0Dashboard
			}
			if mapped, ok := statusMap[value]; ok {
				if negated {
					labels["otel_span_status_code"] = fmt.Sprintf(`!="%s"`, mapped)
				} else {
					labels["otel_span_status_code"] = mapped
				}
				continue
			}
		}

		// Map field name
		dash0Label, warning := MapFieldKibanaToDash0(field)
		if warning != "" {
			warnings = append(warnings, fmt.Sprintf("field %s: %s", field, warning))
		}

		// Handle wildcards
		if strings.HasSuffix(value, "*") {
			prefix := strings.TrimSuffix(value, "*")
			labels[dash0Label] = fmt.Sprintf(`=~"%s.*"`, prefix)
		} else if value == "*" {
			labels[dash0Label] = `!=""`
		} else if negated {
			labels[dash0Label] = fmt.Sprintf(`!="%s"`, value)
		} else {
			labels[dash0Label] = value
		}
	}

	return labels, warnings
}

// PromQLToKQL converts simple PromQL label matchers back to KQL.
func PromQLToKQL(labels map[string]string) (string, []string) {
	var parts []string
	var warnings []string

	for label, value := range labels {
		esField, warning := MapFieldDash0ToKibana(label)
		if warning != "" {
			warnings = append(warnings, warning)
			continue
		}

		// Handle Dash0 status codes back to ECS
		if label == "otel_span_status_code" {
			if ecsVal, ok := Dash0StatusToECS[value]; ok {
				parts = append(parts, fmt.Sprintf(`event.outcome: "%s"`, ecsVal))
				continue
			}
		}

		// Handle regex matchers
		if strings.HasPrefix(value, `=~"`) {
			regex := strings.TrimPrefix(value, `=~"`)
			regex = strings.TrimSuffix(regex, `"`)
			regex = strings.Replace(regex, ".*", "*", 1)
			parts = append(parts, fmt.Sprintf(`%s: %s`, esField, regex))
		} else if strings.HasPrefix(value, `!="`) {
			v := strings.TrimPrefix(value, `!="`)
			v = strings.TrimSuffix(v, `"`)
			if v == "" {
				parts = append(parts, fmt.Sprintf(`%s: *`, esField))
			} else {
				parts = append(parts, fmt.Sprintf(`NOT %s: "%s"`, esField, v))
			}
		} else {
			parts = append(parts, fmt.Sprintf(`%s: "%s"`, esField, value))
		}
	}

	return strings.Join(parts, " AND "), warnings
}
