package model

import "encoding/json"

// KibanaDashboardListItem represents a dashboard in the Kibana list response.
type KibanaDashboardListItem struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	PanelCount int    `json:"panelCount,omitempty"`
	UpdatedAt  string `json:"updatedAt,omitempty"`
}

// KibanaDashboard is the full dashboard definition from Kibana.
type KibanaDashboard struct {
	ID         string                 `json:"id"`
	Attributes KibanaDashboardAttrs   `json:"attributes"`
	References []KibanaReference      `json:"references"`
	Raw        map[string]interface{} `json:"-"` // raw response for passthrough
}

type KibanaDashboardAttrs struct {
	Title      string `json:"title"`
	PanelsJSON string `json:"panelsJSON"` // JSON-encoded array of panels
}

type KibanaReference struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// KibanaPanel is a single panel parsed from panelsJSON.
type KibanaPanel struct {
	Type             string                 `json:"type"`
	GridData         KibanaGridData         `json:"gridData"`
	PanelIndex       string                 `json:"panelIndex"`
	EmbeddableConfig map[string]interface{} `json:"embeddableConfig"`
	Title            string                 `json:"title,omitempty"`
}

type KibanaGridData struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
	I string `json:"i"`
}

// KibanaDataView represents a data view / index pattern.
type KibanaDataView struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	TimeFieldName string `json:"timeFieldName"`
	Name          string `json:"name,omitempty"`
}

// KibanaAlertRule is the full alerting rule from Kibana.
type KibanaAlertRule struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	RuleTypeID string          `json:"rule_type_id"`
	Enabled    bool            `json:"enabled"`
	Tags       []string        `json:"tags"`
	Schedule   KibanaSchedule  `json:"schedule"`
	Params     json.RawMessage `json:"params"` // varies by rule type
}

type KibanaSchedule struct {
	Interval string `json:"interval"`
}

// KibanaAlertParams for .es-query and .index-threshold rules.
type KibanaAlertParams struct {
	AggType             string        `json:"aggType,omitempty"`
	AggField            string        `json:"aggField,omitempty"`
	GroupBy             string        `json:"groupBy,omitempty"`
	TermField           string        `json:"termField,omitempty"`
	Threshold           []float64     `json:"threshold,omitempty"`
	ThresholdComparator string        `json:"thresholdComparator,omitempty"`
	TimeWindowSize      int           `json:"timeWindowSize,omitempty"`
	TimeWindowUnit      string        `json:"timeWindowUnit,omitempty"`
	FilterKuery         string        `json:"filterKuery,omitempty"`
	ESQuery             string        `json:"esQuery,omitempty"`
	SearchType          string        `json:"searchType,omitempty"`
	Index               []string      `json:"index,omitempty"`
	Criteria            []KibanaCriterion `json:"criteria,omitempty"` // for custom_threshold
	GroupByFields       []string      `json:"groupBy,omitempty"`     // for custom_threshold (array form)
	SearchConfiguration *KibanaSearchConfig `json:"searchConfiguration,omitempty"`
}

type KibanaCriterion struct {
	Comparator string       `json:"comparator"`
	Threshold  []float64    `json:"threshold"`
	TimeSize   int          `json:"timeSize"`
	TimeUnit   string       `json:"timeUnit"`
	Metrics    []KibanaMetric `json:"metrics"`
}

type KibanaMetric struct {
	AggType string `json:"aggType"`
	Field   string `json:"field,omitempty"`
}

type KibanaSearchConfig struct {
	Query string `json:"query,omitempty"`
}
