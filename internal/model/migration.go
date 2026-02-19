package model

// MigrationDirection indicates source → destination direction.
type MigrationDirection string

const (
	KibanaToDash0 MigrationDirection = "kibana-to-dash0"
	Dash0ToKibana MigrationDirection = "dash0-to-kibana"
)

// MigrationJob tracks a batch migration.
type MigrationJob struct {
	ID        string           `json:"id"`
	Direction MigrationDirection `json:"direction"`
	Items     []MigrationItem  `json:"items"`
	Status    JobStatus        `json:"status"`
}

type JobStatus string

const (
	JobPending  JobStatus = "pending"
	JobRunning  JobStatus = "running"
	JobComplete JobStatus = "complete"
)

// MigrationItem tracks a single resource being migrated.
type MigrationItem struct {
	ID           string     `json:"id"`
	SourceID     string     `json:"sourceId"`
	Name         string     `json:"name"`
	ResourceType string     `json:"type"` // "dashboard" or "alert"
	Status       ItemStatus `json:"status"`
	Step         string     `json:"step,omitempty"`
	DestID       string     `json:"destId,omitempty"`
	Error        string     `json:"error,omitempty"`
	Warnings     []string   `json:"warnings,omitempty"`
}

type ItemStatus string

const (
	ItemPending ItemStatus = "pending"
	ItemRunning ItemStatus = "running"
	ItemSuccess ItemStatus = "success"
	ItemWarning ItemStatus = "warning"
	ItemError   ItemStatus = "error"
)

// MigrationEvent is sent via SSE during migration.
type MigrationEvent struct {
	EventType string      `json:"eventType"` // item_start, item_progress, item_complete, job_complete
	ItemID    string      `json:"itemId,omitempty"`
	Name      string      `json:"name,omitempty"`
	Type      string      `json:"type,omitempty"`
	Step      string      `json:"step,omitempty"`
	Detail    string      `json:"detail,omitempty"`
	Status    ItemStatus  `json:"status,omitempty"`
	DestID    string      `json:"destId,omitempty"`
	Message   string      `json:"message,omitempty"`
	Warnings  []string    `json:"warnings,omitempty"`
	Total     int         `json:"total,omitempty"`
	Succeeded int         `json:"succeeded,omitempty"`
	WarnCount int         `json:"warnCount,omitempty"`
	Failed    int         `json:"failed,omitempty"`
}

// MigrateRequest is the POST body for /api/migrate.
type MigrateRequest struct {
	Direction    MigrationDirection `json:"direction"`
	DashboardIDs []string          `json:"dashboardIds"`
	AlertIDs     []string          `json:"alertIds"`
}

// PreviewResult holds the source breakdown and converted output.
type PreviewResult struct {
	Source      PreviewSource      `json:"source"`
	Destination PreviewDestination `json:"destination"`
}

type PreviewSource struct {
	Title      string              `json:"title"`
	PanelCount int                 `json:"panelCount"`
	DataViews  int                 `json:"dataViews"`
	Panels     []PreviewPanel      `json:"panels"`
	Warnings   []PreviewWarning    `json:"warnings"`
}

type PreviewDestination struct {
	Title      string           `json:"title"`
	PanelCount int              `json:"panelCount"`
	Layouts    int              `json:"layouts"`
	Panels     []PreviewDestPanel `json:"panels"`
}

type PreviewPanel struct {
	Index   int    `json:"idx"`
	Type    string `json:"type"`
	SubType string `json:"subType,omitempty"`
	Label   string `json:"label"`
	Metric  string `json:"metric"`
	GroupBy string `json:"groupBy,omitempty"`
	Filter  string `json:"filter,omitempty"`
}

type PreviewDestPanel struct {
	Index int    `json:"idx"`
	Type  string `json:"type"`
	Label string `json:"label"`
	Query string `json:"query"`
}

type PreviewWarning struct {
	PanelIndex int    `json:"panelIdx"`
	Field      string `json:"field"`
	Message    string `json:"message"`
}

// AlertPreviewResult holds the converted check rule and any warnings.
type AlertPreviewResult struct {
	Source   KibanaAlertRule `json:"source"`
	Dest     Dash0CheckRule  `json:"dest"`
	Warnings []string        `json:"warnings"`
}
