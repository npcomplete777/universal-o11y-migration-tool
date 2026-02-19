package model

// PersesDashboard is the Dash0 dashboard CRD format.
type PersesDashboard struct {
	Kind     string              `json:"kind"`
	Metadata PersesMeta          `json:"metadata"`
	Spec     PersesDashboardSpec `json:"spec"`
}

type PersesMeta struct {
	Name string `json:"name"`
}

type PersesDashboardSpec struct {
	Display   PersesDisplay       `json:"display"`
	Duration  string              `json:"duration,omitempty"`
	Layouts   []PersesLayout      `json:"layouts,omitempty"`
	Panels    []PersesPanel       `json:"panels"`
	Variables []interface{}       `json:"variables,omitempty"`
}

type PersesDisplay struct {
	Name string `json:"name"`
}

type PersesLayout struct {
	Kind string          `json:"kind"`
	Spec PersesGridSpec  `json:"spec"`
}

type PersesGridSpec struct {
	Display PersesGridDisplay `json:"display"`
	Items   []PersesGridItem  `json:"items"`
}

type PersesGridDisplay struct {
	Collapse PersesCollapse `json:"collapse"`
	Title    string         `json:"title"`
}

type PersesCollapse struct {
	Open bool `json:"open"`
}

type PersesGridItem struct {
	Content PersesRef `json:"content"`
	Height  int       `json:"height"`
	Width   int       `json:"width"`
	X       int       `json:"x"`
	Y       int       `json:"y"`
}

type PersesRef struct {
	Ref string `json:"$ref"`
}

// PersesPanel is a single panel in a Perses dashboard.
type PersesPanel struct {
	Kind string         `json:"kind"`
	Spec PersesPanelSpec `json:"spec"`
}

type PersesPanelSpec struct {
	Display PersesDisplay       `json:"display"`
	Plugin  PersesPlugin        `json:"plugin"`
	Queries []PersesQuery       `json:"queries"`
}

type PersesPlugin struct {
	Kind string                 `json:"kind"`
	Spec map[string]interface{} `json:"spec,omitempty"`
}

type PersesQuery struct {
	Kind string          `json:"kind"`
	Spec PersesQuerySpec `json:"spec"`
}

type PersesQuerySpec struct {
	Plugin PersesQueryPlugin `json:"plugin"`
}

type PersesQueryPlugin struct {
	Kind string                  `json:"kind"`
	Spec PersesPromQLQuerySpec   `json:"spec"`
}

type PersesPromQLQuerySpec struct {
	Query            string `json:"query"`
	SeriesNameFormat string `json:"seriesNameFormat,omitempty"`
}

// Dash0CheckRule is a Dash0 alerting check rule.
type Dash0CheckRule struct {
	Name         string            `json:"name"`
	Expression   string            `json:"expression"`
	Interval     string            `json:"interval"`
	For          string            `json:"for"`
	KeepFiringFor string           `json:"keepFiringFor,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
	Annotations  map[string]string `json:"annotations,omitempty"`
}

// Dash0CheckRuleResponse is what comes back from the Dash0 API after creation.
type Dash0CheckRuleResponse struct {
	ID     string `json:"id"`
	Origin string `json:"origin"`
	Name   string `json:"name"`
}

// Dash0DashboardResponse is returned from Dash0 dashboard APIs.
type Dash0DashboardResponse struct {
	Origin  string `json:"origin"`
	Version int    `json:"version"`
}
