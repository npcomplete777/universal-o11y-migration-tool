package convert

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/aaronjacobs/o11y-migrator/internal/model"
)

// ReverseAlertResult holds the Kibana alert rule and any warnings.
type ReverseAlertResult struct {
	Rule     model.KibanaAlertRule
	Warnings []string
}

// Dash0AlertToKibana converts a Dash0 check rule to a Kibana alert rule.
func Dash0AlertToKibana(checkRule model.Dash0CheckRule) (*ReverseAlertResult, error) {
	var warnings []string

	// Parse the PromQL expression to extract components
	expr := checkRule.Expression
	threshold, comparator, baseExpr := parseThreshold(expr)

	// Determine rule type and params from the expression pattern
	aggType, esFilters, timeWindow := analyzePromQL(baseExpr)

	// Convert PromQL label matchers back to KQL
	kql, w := PromQLToKQL(esFilters)
	warnings = append(warnings, w...)

	// Parse time window from the expression range selector
	windowSize, windowUnit := parseTimeWindow(timeWindow)
	if windowSize == 0 {
		// Fallback: parse from the check rule's 'for' field
		windowSize, windowUnit = parseTimeWindow(checkRule.For)
	}

	// Build Kibana alert params
	params := model.KibanaAlertParams{
		AggType:             aggType,
		Threshold:           []float64{threshold},
		ThresholdComparator: comparator,
		TimeWindowSize:      windowSize,
		TimeWindowUnit:      windowUnit,
		FilterKuery:         kql,
	}

	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("marshaling params: %w", err)
	}

	// Map Dash0 labels back to Kibana tags
	tags := labelsToTags(checkRule.Labels)

	// Parse interval
	interval := checkRule.Interval
	if interval == "" {
		interval = "1m"
	}

	rule := model.KibanaAlertRule{
		Name:       checkRule.Name,
		RuleTypeID: ".es-query",
		Enabled:    true,
		Tags:       tags,
		Schedule:   model.KibanaSchedule{Interval: interval},
		Params:     json.RawMessage(paramsJSON),
	}

	return &ReverseAlertResult{Rule: rule, Warnings: warnings}, nil
}

// parseThreshold extracts threshold value, comparator, and base expression.
// E.g., "sum(...) > 100" → (100, ">", "sum(...)")
var thresholdRegex = regexp.MustCompile(`(.+?)\s*(>=|<=|>|<)\s*([\d.]+)\s*$`)

func parseThreshold(expr string) (float64, string, string) {
	matches := thresholdRegex.FindStringSubmatch(strings.TrimSpace(expr))
	if len(matches) < 4 {
		return 0, ">", expr
	}
	var val float64
	fmt.Sscanf(matches[3], "%f", &val)
	return val, matches[2], strings.TrimSpace(matches[1])
}

// analyzePromQL determines the aggregation type and extracts filters from a PromQL expression.
func analyzePromQL(expr string) (string, map[string]string, string) {
	filters := make(map[string]string)

	// Extract time window from range selectors like [5m], [10m]
	rangeRegex := regexp.MustCompile(`\[(\d+[smhd])\]`)
	rangeMatches := rangeRegex.FindStringSubmatch(expr)
	var timeWindow string
	if len(rangeMatches) > 1 {
		timeWindow = rangeMatches[1]
	}

	// Detect histogram_quantile → percentile
	if strings.Contains(expr, "histogram_quantile") {
		pctVal := extractPercentile(expr)
		if pctVal >= 0.99 {
			return "p99", filters, timeWindow
		} else if pctVal >= 0.95 {
			return "p95", filters, timeWindow
		}
		return "avg", filters, timeWindow
	}

	// Extract label matchers from the selector
	selectorRegex := regexp.MustCompile(`\{([^}]+)\}`)
	selectorMatches := selectorRegex.FindStringSubmatch(expr)
	if len(selectorMatches) > 1 {
		// Parse label matchers
		matchers := selectorMatches[1]
		pairs := splitMatchers(matchers)
		for _, pair := range pairs {
			pair = strings.TrimSpace(pair)
			// Skip the metric name selector
			if strings.HasPrefix(pair, "__name__") || strings.HasPrefix(pair, "otel_metric_name") {
				continue
			}

			// Parse key=value, key!="value", key=~"regex"
			for _, op := range []string{"!=", "=~", "!~", "="} {
				if idx := strings.Index(pair, op); idx > 0 {
					key := strings.TrimSpace(pair[:idx])
					val := strings.TrimSpace(pair[idx+len(op):])
					val = strings.Trim(val, `"`)
					filters[key] = val
					break
				}
			}
		}
	}

	// Detect count/increase/rate
	if strings.Contains(expr, "increase(") || strings.Contains(expr, "rate(") {
		return "count", filters, timeWindow
	}

	return "count", filters, timeWindow
}

// splitMatchers splits a label matcher string respecting quoted values.
func splitMatchers(matchers string) []string {
	var result []string
	var current strings.Builder
	inQuotes := false

	for _, ch := range matchers {
		switch {
		case ch == '"':
			inQuotes = !inQuotes
			current.WriteRune(ch)
		case ch == ',' && !inQuotes:
			result = append(result, current.String())
			current.Reset()
		default:
			current.WriteRune(ch)
		}
	}
	if current.Len() > 0 {
		result = append(result, current.String())
	}
	return result
}

// parseTimeWindow extracts size and unit from a duration string like "5m", "1h".
func parseTimeWindow(duration string) (int, string) {
	if duration == "" {
		return 5, "m" // default
	}
	duration = strings.TrimSpace(duration)

	var size int
	var unit string
	fmt.Sscanf(duration, "%d", &size)

	// Extract unit (last character)
	for i := len(duration) - 1; i >= 0; i-- {
		ch := duration[i]
		if ch >= '0' && ch <= '9' {
			break
		}
		unit = string(ch) + unit
	}

	if size == 0 {
		size = 5
	}
	if unit == "" {
		unit = "m"
	}

	return size, unit
}

// labelsToTags converts Dash0 labels back to Kibana tags.
func labelsToTags(labels map[string]string) []string {
	var tags []string
	for k, v := range labels {
		switch k {
		case "severity":
			tags = append(tags, v)
		case "source":
			// skip migration metadata
		default:
			if v == "true" {
				tags = append(tags, k)
			} else {
				tags = append(tags, fmt.Sprintf("%s:%s", k, v))
			}
		}
	}
	return tags
}
