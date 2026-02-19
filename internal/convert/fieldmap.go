package convert

import "strings"

// Direction-aware field mapping: Kibana ES fields ↔ Dash0 PromQL labels

// KibanaToDash0Fields maps Kibana/ES/ECS field names to Dash0 PromQL label names.
var KibanaToDash0Fields = map[string]string{
	"service.name":               "service_name",
	"service.version":            "service_version",
	"service.namespace":          "service_namespace",
	"http.response.status_code":  "http_response_status_code",
	"http.status_code":           "http_response_status_code",
	"http.request.method":        "http_request_method",
	"http.method":                "http_request_method",
	"http.route":                 "http_route",
	"rpc.method":                 "rpc_method",
	"rpc.service":                "rpc_service",
	"span.status.code":           "otel_span_status_code",
	"k8s.deployment.name":        "k8s_deployment_name",
	"k8s.namespace.name":         "k8s_namespace_name",
	"k8s.pod.name":               "k8s_pod_name",
	"otel_log_severity_range":    "otel_log_severity_range",
	"otel_span_status_code":      "otel_span_status_code",
}

// Dash0ToKibanaFields maps Dash0 PromQL labels back to Kibana/ES field names.
var Dash0ToKibanaFields = map[string]string{
	"service_name":               "service.name",
	"service_version":            "service.version",
	"service_namespace":          "service.namespace",
	"http_response_status_code":  "http.response.status_code",
	"http_request_method":        "http.request.method",
	"http_route":                 "http.route",
	"rpc_method":                 "rpc.method",
	"rpc_service":                "rpc.service",
	"otel_span_status_code":      "span.status.code",
	"k8s_deployment_name":        "k8s.deployment.name",
	"k8s_namespace_name":         "k8s.namespace.name",
	"k8s_pod_name":               "k8s.pod.name",
	"otel_log_severity_range":    "otel_log_severity_range",
}

// NonExistentDash0Labels are fields that do NOT exist as PromQL labels in Dash0.
// Using these will silently return no data.
var NonExistentDash0Labels = map[string]string{
	"span_name":                 "Span name has too-high cardinality; use http_route or rpc_method",
	"dash0_operation_name":      "Same as span_name; use http_route or rpc_method",
	"otel_span_kind":            "Span kind is not a PromQL label; use otel_span_status_code",
	"span_kind":                 "Span kind is not a PromQL label",
	"event_action":              "ECS field, absent in OTel-native Dash0",
	"agent_name":                "ECS field, absent in OTel-native Dash0",
	"rpc_connect_rpc_error_code": "Zero cardinality; use otel_span_status_code=\"Error\"",
	"rpc_system":                "Not promoted as label; use rpc_service and rpc_method",
}

// NonExistentKibanaFields are Dash0-specific fields that don't exist in Kibana ES.
var NonExistentKibanaFields = map[string]string{
	"otel_metric_name": "Dash0-specific synthetic metric selector",
}

// MapFieldKibanaToDash0 converts a Kibana ES field name to a Dash0 PromQL label.
// If not found in the explicit map, it applies the dots→underscores convention.
func MapFieldKibanaToDash0(esField string) (label string, warning string) {
	if mapped, ok := KibanaToDash0Fields[esField]; ok {
		return mapped, ""
	}
	// Default: dots → underscores
	candidate := strings.ReplaceAll(esField, ".", "_")
	if reason, bad := NonExistentDash0Labels[candidate]; bad {
		return candidate, reason
	}
	return candidate, ""
}

// MapFieldDash0ToKibana converts a Dash0 PromQL label to a Kibana ES field name.
func MapFieldDash0ToKibana(label string) (esField string, warning string) {
	if mapped, ok := Dash0ToKibanaFields[label]; ok {
		return mapped, ""
	}
	if reason, bad := NonExistentKibanaFields[label]; bad {
		return label, reason
	}
	// Default: underscores → dots
	return strings.ReplaceAll(label, "_", "."), ""
}

// ECSStatusToDash0 maps ECS event.outcome values to Dash0 otel_span_status_code.
// Dashboard context uses title-case ("Error"), alert context uses UPPERCASE ("ERROR").
var ECSStatusToDash0Dashboard = map[string]string{
	"failure": "Error",
	"success": "Ok",
	"unknown": "Unset",
}

var ECSStatusToDash0Alert = map[string]string{
	"failure": "ERROR",
	"success": "OK",
	"unknown": "UNSET",
}

// Dash0StatusToECS maps Dash0 status codes back to ECS event.outcome.
var Dash0StatusToECS = map[string]string{
	"Error":  "failure",
	"ERROR":  "failure",
	"Ok":     "success",
	"OK":     "success",
	"Unset":  "unknown",
	"UNSET":  "unknown",
}

// Dash0 metric selectors differ between dashboard and alert contexts.
// Dashboards: {__name__="dash0.spans"}
// Alerts:     {otel_metric_name="dash0.spans"}

const (
	DashboardMetricSelector = `__name__`
	AlertMetricSelector     = `otel_metric_name`
)

// Dash0 synthetic metric names.
const (
	MetricSpans         = "dash0.spans"
	MetricSpansDuration = "dash0.spans.duration"
	MetricSpansBucket   = "dash0_spans_duration_bucket"
	MetricLogs          = "dash0.logs"
	MetricSpanEvents    = "dash0.span.events"
)

// LensVisTypeToDash0Plugin maps Kibana Lens visualizationType to Dash0 panel plugin kind.
var LensVisTypeToDash0Plugin = map[string]string{
	"lnsXY":        "TimeSeriesChart",
	"lnsPie":       "PieChart",
	"lnsDatatable": "TimeSeriesTable",
	"lnsMetric":    "StatChart",
	"lnsGauge":     "GaugeChart",
}

// Dash0PluginToLensVisType maps Dash0 panel plugin kinds back to Kibana Lens types.
var Dash0PluginToLensVisType = map[string]string{
	"TimeSeriesChart": "lnsXY",
	"PieChart":        "lnsPie",
	"TimeSeriesTable": "lnsDatatable",
	"StatChart":       "lnsMetric",
	"GaugeChart":      "lnsGauge",
}

// KibanaComparatorToPromQL maps Kibana threshold comparators to PromQL operators.
var KibanaComparatorToPromQL = map[string]string{
	">":  ">",
	">=": ">=",
	"<":  "<",
	"<=": "<=",
}
