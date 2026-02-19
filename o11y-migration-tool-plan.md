# O11y Migration Tool — Architecture & Implementation Plan

> **Codename**: `o11y-migrator`
> **Target**: Mac M4, OrbStack, k3d clusters (no Pi)
> **Stack**: Go orchestration service + Next.js React frontend
> **Scope**: Kibana → Dash0 migration (dashboards + alerts). Extensible to future source/destination pairs.

---

## 1. System Architecture

```
┌──────────────────────────────────────────────────────────────┐
│                     Next.js Frontend                          │
│   React 19 + Tailwind + shadcn/ui + Framer Motion            │
│   Port 3000                                                   │
│                                                               │
│   ┌─────────────┐  ┌──────────────┐  ┌────────────────────┐  │
│   │ Source Panel │  │ Canvas/Diff  │  │ Destination Panel  │  │
│   │ (Kibana)    │◄─┤ Preview Area ├─►│ (Dash0)            │  │
│   └─────────────┘  └──────────────┘  └────────────────────┘  │
│          ▲               ▲                    ▲               │
└──────────┼───────────────┼────────────────────┼───────────────┘
           │               │                    │
           │         REST / SSE                 │
           │               │                    │
┌──────────▼───────────────▼────────────────────▼───────────────┐
│              Go Orchestration Service                          │
│              Port 8080                                         │
│                                                               │
│   ┌──────────────────────────────────────────────────────┐    │
│   │  Migration Engine                                     │    │
│   │  - Conversion Logic (Lens → Perses CRD)              │    │
│   │  - KQL → PromQL Transformer                          │    │
│   │  - Field Mapping Registry                            │    │
│   │  - Alert Rule Converter                              │    │
│   └──┬──────────────────────────────────────────────┬────┘    │
│      │                                              │         │
│   ┌──▼─────────────┐                     ┌──────────▼──────┐  │
│   │  MCP Client    │                     │  MCP Client     │  │
│   │  (Kibana)      │                     │  (Dash0)        │  │
│   │  stdio/tcp     │                     │  stdio/tcp      │  │
│   └──┬─────────────┘                     └──────────┬──────┘  │
└──────┼──────────────────────────────────────────────┼─────────┘
       │                                              │
┌──────▼─────────────┐                     ┌──────────▼──────┐
│  Kibana Go MCP     │                     │  Dash0 Go MCP   │
│  Server (existing) │                     │  Server (exist.) │
└────────────────────┘                     └─────────────────┘
```

### Why this shape

- **Go orchestration** owns all conversion logic, mapping tables, and workflow sequencing. All the domain knowledge from `migrate-to-dash0.md` lives here as typed Go structs and functions — not scattered across frontend API routes.
- **MCP clients** in Go speak to your existing MCP servers via stdio or TCP. The orchestration service manages MCP lifecycle (spawn, health check, reconnect).
- **Next.js** is a pure presentation layer. It calls the Go service's REST API, renders state, and streams migration progress via SSE (Server-Sent Events).
- **No middleware MCP**. The Go service is a regular HTTP server that internally uses MCP clients. The frontend never touches MCP.

---

## 2. Go Orchestration Service

### 2.1 Project Structure

```
cmd/
  migrator/
    main.go                    # HTTP server, MCP client init, graceful shutdown

internal/
  api/
    handler.go                 # HTTP handlers (gin or chi router)
    middleware.go              # CORS, request logging, error recovery
    sse.go                     # SSE stream for migration progress events

  mcp/
    client.go                  # Generic MCP client wrapper (spawn, call tool, reconnect)
    kibana.go                  # Typed wrappers: ListDashboards, GetDashboard, GetDataView,
                               #   FindRules, GetRule
    dash0.go                   # Typed wrappers: CreateDashboard, UpdateDashboard, GetDashboard,
                               #   CreateCheckRule, QuerySpans, QueryLogs

  convert/
    dashboard.go               # Kibana Lens panel → Perses CRD panel conversion
    dashboard_test.go          # Table-driven tests with real Kibana panel JSON fixtures
    alert.go                   # Kibana alert rule → Dash0 check rule conversion
    alert_test.go
    promql.go                  # KQL → PromQL transformer, aggregation mapping
    promql_test.go
    fieldmap.go                # OTel field → PromQL label registry (the mapping tables)
    layout.go                  # Grid layout calculator (auto-arrange panels into 24-unit grid)

  model/
    kibana.go                  # Typed structs for Kibana API responses (dashboard, panel, rule)
    dash0.go                   # Typed structs for Perses CRD, check rules
    migration.go               # MigrationJob, MigrationItem, status enums

  workflow/
    migrate_dashboard.go       # Full dashboard workflow: enumerate → convert → create → update → verify
    migrate_alert.go           # Full alert workflow: enumerate → convert → create
    orchestrator.go            # Runs migration jobs, emits progress events to SSE channel

config/
  config.go                    # Env-based config: MCP binary paths, ports, timeouts
```

### 2.2 REST API

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/health` | Health check (includes MCP connectivity status) |
| `GET` | `/api/source/dashboards` | List all Kibana dashboards (id, title, panel count, last modified) |
| `GET` | `/api/source/dashboards/:id` | Get full dashboard definition |
| `GET` | `/api/source/dashboards/:id/preview` | Convert and return the Perses CRD preview (no write) |
| `GET` | `/api/source/alerts` | List all Kibana alert rules (id, name, type, enabled, interval) |
| `GET` | `/api/source/alerts/:id` | Get full alert rule definition |
| `GET` | `/api/source/alerts/:id/preview` | Convert and return check rule preview (no write) |
| `POST` | `/api/migrate` | Start migration job. Body: `{dashboardIds: [...], alertIds: [...]}` |
| `GET` | `/api/migrate/:jobId/stream` | SSE stream for job progress events |
| `GET` | `/api/migrate/:jobId/status` | Poll-based fallback: job status + per-item results |
| `GET` | `/api/destination/dashboards` | List existing Dash0 dashboards (for conflict detection) |
| `GET` | `/api/destination/alerts` | List existing Dash0 check rules |

### 2.3 SSE Progress Events

The migration stream emits typed JSON events:

```
event: item_start
data: {"itemId": "abc123", "type": "dashboard", "name": "Service Overview", "step": "converting"}

event: item_progress
data: {"itemId": "abc123", "step": "creating", "detail": "POST to Dash0 API"}

event: item_progress
data: {"itemId": "abc123", "step": "updating", "detail": "Persisting layouts (create→update workaround)"}

event: item_complete
data: {"itemId": "abc123", "status": "success", "dash0Id": "api-xyzw", "url": "https://app.dash0.com/..."}

event: item_complete
data: {"itemId": "def456", "status": "warning", "message": "2 panels had unmappable fields", "warnings": [...]}

event: item_complete
data: {"itemId": "ghi789", "status": "error", "message": "Dash0 API returned 409 conflict"}

event: job_complete
data: {"total": 5, "succeeded": 4, "warnings": 1, "failed": 0}
```

### 2.4 Conversion Engine — Key Design Decisions

The conversion logic from `migrate-to-dash0.md` is encoded as:

1. **`fieldmap.go`** — A `map[string]string` registry plus a `MapField(esField string) string` function. Dots → underscores, plus the explicit overrides (e.g., `span.status.code` → `otel_span_status_code`). Includes a `NonExistentLabels` set for validation warnings.

2. **`promql.go`** — Functions for each conversion pattern:
   - `CountToRate(metric, groupBy []string, filters map[string]string) string`
   - `DurationHistogram(quantile float64, groupBy []string) string`
   - `KQLToLabelMatchers(kql string) (map[string]string, error)`
   - `AggTypeToPromQL(aggType, metric, window string, groupBy []string) string`

3. **`dashboard.go`** — Panel-by-panel converter. Reads Lens `visualizationType` + layer columns, emits `model.PersesPanel`. Handles the hard-won lessons: `seriesNameFormat` always set, `$__rate_interval`, `* 1000` for durations, `__name__` selector syntax, title-case status codes.

4. **`layout.go`** — Auto-layout engine. Takes N panels, assigns grid positions. Rules: StatCharts get width=6 (quarter), TimeSeriesCharts get width=12 (half), Tables and PieCharts get width=12, full-width for single panels. Fills rows left-to-right, top-to-bottom.

5. **`alert.go`** — Rule type router. Dispatches on `rule_type_id` (`.es-query`, `.index-threshold`, `observability.rules.custom_threshold`) to specialized converters. Each builds a `model.CheckRule` with expression, interval, for, labels, annotations.

### 2.5 Dashboard Create→Update Workaround

Codified in `workflow/migrate_dashboard.go`:

```go
func (w *DashboardWorkflow) Execute(ctx context.Context, crd model.PersesDashboard) (*Result, error) {
    // Step 1: Create (layouts will be silently dropped)
    created, err := w.dash0.CreateDashboard(ctx, crd)
    if err != nil {
        return nil, fmt.Errorf("create failed: %w", err)
    }

    // Step 2: Immediately update with same body to persist layouts
    updated, err := w.dash0.UpdateDashboard(ctx, created.Origin, crd)
    if err != nil {
        return nil, fmt.Errorf("update failed (layouts not persisted): %w", err)
    }

    // Step 3: Verify
    verified, err := w.dash0.GetDashboard(ctx, created.Origin)
    if err != nil || len(verified.Spec.Layouts) == 0 {
        return nil, fmt.Errorf("verification failed: layouts missing after update")
    }

    return &Result{Origin: created.Origin, Version: verified.Version}, nil
}
```

---

## 3. Frontend — UI Design Specification

### 3.1 Design Language

**Aesthetic**: Industrial-utilitarian meets blueprint. Think engineering control room — functional density, monospaced accents, deliberate color coding for system states. Dark theme primary (observability tools live in dark mode). The metaphor is a **transfer console** — moving signal from one system to another.

**Palette**:
- Background: `#0C0E14` (near-black with blue undertone)
- Surface: `#141720` (cards, panels)
- Surface elevated: `#1C2030` (hover states, active items)
- Border: `#2A2F40` (subtle structural lines)
- Text primary: `#E8ECF4` (warm white)
- Text secondary: `#7A82A0` (muted steel)
- Source accent (Kibana): `#F04E98` (Elastic pink) — used for source-side indicators
- Destination accent (Dash0): `#00D4AA` (Dash0 teal/green) — used for destination-side indicators
- Warning: `#FFB020`
- Error: `#FF4D6A`
- Success: `#00D4AA` (same as destination — migration complete = landed in Dash0)

**Typography**:
- Display/headers: `JetBrains Mono` (monospaced, engineering feel)
- Body: `IBM Plex Sans` (clean, technical, great readability)
- Code/queries: `JetBrains Mono` at reduced size

### 3.2 Layout — The Transfer Console

```
┌──────────────────────────────────────────────────────────────────────┐
│  ┌─ Header Bar ────────────────────────────────────────────────────┐ │
│  │  ⬡ O11y Migrator          [Kibana ●] ——→ [● Dash0]    [⚙]    │ │
│  └─────────────────────────────────────────────────────────────────┘ │
│                                                                      │
│  ┌─ Resource Nav (vertical tabs) ──┐  ┌─ Main Canvas ────────────┐  │
│  │                                  │  │                          │  │
│  │  ┌────────────────────────────┐  │  │  (content changes based  │  │
│  │  │  📊 Dashboards        (4) │  │  │   on nav selection and   │  │
│  │  └────────────────────────────┘  │  │   workflow state)        │  │
│  │  ┌────────────────────────────┐  │  │                          │  │
│  │  │  🔔 Alerts            (7) │  │  │                          │  │
│  │  └────────────────────────────┘  │  │                          │  │
│  │                                  │  │                          │  │
│  │  ── Source Items ─────────────   │  │                          │  │
│  │                                  │  │                          │  │
│  │  [Select All / None]             │  │                          │  │
│  │  ☑ Service Overview              │  │                          │  │
│  │  ☑ Error Rates                   │  │                          │  │
│  │  ☐ Latency Deep Dive            │  │                          │  │
│  │  ☐ Log Volume                    │  │                          │  │
│  │                                  │  │                          │  │
│  │                                  │  │                          │  │
│  │  ┌────────────────────────────┐  │  │                          │  │
│  │  │  ▶ Migrate Selected  (2)  │  │  │                          │  │
│  │  └────────────────────────────┘  │  │                          │  │
│  └──────────────────────────────────┘  └──────────────────────────┘  │
│                                                                      │
│  ┌─ Status Bar ────────────────────────────────────────────────────┐ │
│  │  Kibana: connected (8.15.3)  │  Dash0: connected  │  Ready    │ │
│  └─────────────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────────────┘
```

### 3.3 Detailed Component Specs

#### Header Bar
- Left: Logo mark (hexagonal "⬡" glyph in gradient from pink→teal) + "O11y Migrator" in JetBrains Mono, weight 700.
- Center: Connection indicator. Two pills — `[Kibana ●]` with pink dot and `[● Dash0]` with teal dot — connected by an animated dashed line arrow (`——→`) that pulses during active migration. Pills show connection status: green dot = connected, red = disconnected, yellow = reconnecting. Clicking a pill opens a settings popover for that connection (URL, auth token).
- Right: Settings gear icon for global config.

#### Resource Nav Sidebar (Left, 280px wide)
- **Two top-level tabs** styled as large clickable cards: "Dashboards" and "Alerts". Each shows the count fetched from source. Active tab has a left border accent (pink for source context) and slightly elevated background.
- Below the tabs: **item list** for the active resource type. Each item is a row:
  - Checkbox (custom styled — pink when checked)
  - Name (truncated with tooltip)
  - Metadata badge: panel count for dashboards, rule type for alerts
  - Subtle status icon if already migrated (teal check) or has warnings (yellow dot)
- **Batch controls** at top of list: "Select All" / "Select None" toggle link. A filter/search input for long lists.
- **Action button** pinned to bottom of sidebar: "▶ Migrate Selected (N)" — large, prominent, teal background. Disabled (dimmed) when nothing is selected. Pulses gently when items are selected to invite action.

#### Main Canvas (right side, fills remaining width)

The canvas has **three states** based on workflow phase:

**State 1: Empty / Selection**
When no item is selected for preview, show a subtle empty state:
- Large faded icon (arrow from pink to teal)
- "Select items to preview or migrate"
- Connection summary: "4 dashboards, 7 alerts available from Kibana"

**State 2: Preview (single item clicked, not checked)**
Clicking an item name (not the checkbox) shows a **split preview**:

```
┌─ Preview ──────────────────────────────────────────────────────────┐
│                                                                     │
│  ┌─ Source (Kibana) ──────────────┐  ┌─ Destination (Dash0) ─────┐ │
│  │                                 │  │                           │ │
│  │  Dashboard: Service Overview    │  │  Dashboard (Perses CRD)   │ │
│  │  5 panels · 2 data views       │  │  5 panels · 1 layout      │ │
│  │                                 │  │                           │ │
│  │  ┌─ Panel 1 ────────────────┐  │  │  ┌─ Panel 1 ───────────┐ │ │
│  │  │ Type: lnsXY (line)       │  │  │  │ Type: TimeSeriesChart│ │ │
│  │  │ Metric: count            │  │  │  │ Query:               │ │ │
│  │  │ Group: service.name      │  │  │  │ sum by (service_name)│ │ │
│  │  │ Filter: (none)           │  │  │  │ (rate({__name__=     │ │ │
│  │  └──────────────────────────┘  │  │  │ "dash0.spans"}[...]))│ │ │
│  │                                 │  │  └─────────────────────┘ │ │
│  │  ┌─ Panel 2 ────────────────┐  │  │  ┌─ Panel 2 ───────────┐ │ │
│  │  │ Type: lnsMetric          │  │  │  │ Type: StatChart      │ │ │
│  │  │ Metric: unique_count     │  │  │  │ Query: count(count   │ │ │
│  │  │ ...                      │  │  │  │ by (service_name)... │ │ │
│  │  └──────────────────────────┘  │  │  └─────────────────────┘ │ │
│  │                                 │  │                           │ │
│  │  ⚠ 1 warning:                  │  │                           │ │
│  │  Panel 4 uses span_name        │  │  → Remapped to http_route │ │
│  │  (not a Dash0 label)           │  │                           │ │
│  └─────────────────────────────────┘  └───────────────────────────┘ │
│                                                                     │
│  [View Raw JSON ▾]    [Copy Perses CRD]    [▶ Migrate This]        │
└─────────────────────────────────────────────────────────────────────┘
```

The source side is tinted with a faint pink left border, destination with teal. Panels are shown as compact cards with the key conversion details — not the full JSON, but a human-readable summary. Warnings (unmappable fields, cardinality issues) are called out inline with yellow indicators.

A collapsible "View Raw JSON" section shows the full Perses CRD in a syntax-highlighted code block (use `@uiw/react-json-view` or similar).

**State 3: Migration In Progress**

When "Migrate Selected" is clicked, the canvas switches to a **migration tracker**:

```
┌─ Migration Progress ───────────────────────────────────────────────┐
│                                                                     │
│  Migrating 3 items...                                              │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ 2/3                │
│                                                                     │
│  ✅ Service Overview              Dashboard    ─→  api-f8a2c       │
│     Created → Updated → Verified                   [Open in Dash0] │
│                                                                     │
│  ✅ Error Rate Alert              Check Rule   ─→  rule-9b1e       │
│     Converted → Created                            [Open in Dash0] │
│                                                                     │
│  ⏳ Latency Deep Dive             Dashboard    ─→  Converting...   │
│     ━━━━━━━━━━━━━━━━━━░░░░░░░░░░░                                 │
│                                                                     │
│  ── Completed ──                                                    │
│  2 succeeded · 0 warnings · 0 failed                               │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

Each item shows real-time step progression (via SSE). Completed items show the Dash0 resource ID and a direct link. The progress bar is teal, filling left to right. Failed items show in red with the error message and a "Retry" button.

### 3.4 Interaction Patterns

1. **Click item name** → Preview in canvas (no selection change)
2. **Click checkbox** → Toggle selection (item appears in "Migrate Selected" count)
3. **Double-click item** → Select + Preview simultaneously
4. **"Migrate Selected" button** → Confirmation dialog with item count and type breakdown, then starts migration
5. **During migration** → Sidebar items update with status icons in real-time. Completed items get a teal checkmark. Items in progress show a subtle spinner.
6. **Post-migration** → Canvas stays on the results view. Sidebar items that were migrated show persistent teal check. Re-selecting them shows a "Already migrated" state with the Dash0 link and option to "Re-migrate (overwrite)".

### 3.5 Settings Popover (Connection Config)

Clicking the Kibana or Dash0 pill in the header opens a compact popover:

**Kibana**:
- Base URL (e.g., `http://localhost:5601`)
- Space ID (optional, default: `default`)
- API Key or Basic Auth
- "Test Connection" button → shows version string on success

**Dash0**:
- API URL (e.g., `https://api.dash0.com`)
- Auth Token
- Dataset (optional)
- "Test Connection" button

Connection settings persist to `localStorage` (or a simple config file the Go service reads).

---

## 4. Frontend Technical Spec

### 4.1 Project Structure

```
frontend/
  src/
    app/
      layout.tsx               # Root layout, font loading, theme
      page.tsx                  # Single page app — the migration console
      globals.css              # Tailwind config, custom properties, animations

    components/
      header/
        HeaderBar.tsx          # Logo, connection pills, settings
        ConnectionPill.tsx     # Source/destination status indicator
        ConnectionPopover.tsx  # Settings form for each connection

      sidebar/
        ResourceNav.tsx        # Dashboards/Alerts tabs + item list
        ResourceTab.tsx        # Individual tab card
        ItemList.tsx           # Scrollable checklist with search
        ItemRow.tsx            # Single item row with checkbox, name, badges
        MigrateButton.tsx      # Pinned action button

      canvas/
        Canvas.tsx             # State router: empty | preview | migration
        EmptyState.tsx         # Default empty view
        PreviewPane.tsx        # Split source/destination preview
        SourcePanel.tsx        # Kibana-side panel breakdown
        DestinationPanel.tsx   # Dash0-side Perses CRD breakdown
        PanelCard.tsx          # Individual panel summary card
        WarningBadge.tsx       # Conversion warning callout
        JsonViewer.tsx         # Collapsible raw JSON view
        MigrationTracker.tsx   # Progress view during migration
        MigrationItem.tsx      # Single item progress row

      status/
        StatusBar.tsx          # Bottom status bar
        ConnectionStatus.tsx   # Per-connection status indicator

    hooks/
      useApi.ts                # Fetch wrapper for Go service REST API
      useMigration.ts          # SSE subscription for migration progress
      useConnections.ts        # Connection state + persistence
      useSelection.ts          # Selected items state management

    lib/
      api.ts                   # API client (typed endpoints matching Go REST API)
      types.ts                 # Shared TypeScript types mirroring Go models
      constants.ts             # Colors, config defaults

  public/
    fonts/                     # JetBrains Mono, IBM Plex Sans (self-hosted)
```

### 4.2 Key Dependencies

```json
{
  "dependencies": {
    "next": "^15",
    "react": "^19",
    "tailwindcss": "^4",
    "@radix-ui/react-checkbox": "latest",
    "@radix-ui/react-popover": "latest",
    "@radix-ui/react-tooltip": "latest",
    "@radix-ui/react-dialog": "latest",
    "framer-motion": "^11",
    "lucide-react": "latest",
    "clsx": "latest"
  }
}
```

No shadcn/ui install — use Radix primitives directly and style with Tailwind for full control over the industrial aesthetic. No generic component library look.

### 4.3 SSE Integration

```typescript
// hooks/useMigration.ts
export function useMigration() {
  const [events, setEvents] = useState<MigrationEvent[]>([]);
  const [status, setStatus] = useState<'idle' | 'running' | 'complete'>('idle');

  const startMigration = async (dashboardIds: string[], alertIds: string[]) => {
    const { jobId } = await api.post('/api/migrate', { dashboardIds, alertIds });
    setStatus('running');

    const es = new EventSource(`http://localhost:8080/api/migrate/${jobId}/stream`);

    es.addEventListener('item_start', (e) => { /* update item state */ });
    es.addEventListener('item_progress', (e) => { /* update step */ });
    es.addEventListener('item_complete', (e) => { /* mark done */ });
    es.addEventListener('job_complete', (e) => {
      setStatus('complete');
      es.close();
    });

    return () => es.close();
  };

  return { events, status, startMigration };
}
```

---

## 5. Development & Deployment

### 5.1 Local Dev (OrbStack / k3d)

```yaml
# docker-compose.dev.yml
services:
  migrator:
    build: ./cmd/migrator
    ports: ["8080:8080"]
    volumes:
      - ./config:/app/config
    environment:
      - KIBANA_MCP_BINARY=/usr/local/bin/kibana-mcp
      - DASH0_MCP_BINARY=/usr/local/bin/dash0-mcp
      - KIBANA_URL=http://host.docker.internal:5601
      - DASH0_API_URL=https://api.dash0.com
      - DASH0_AUTH_TOKEN=${DASH0_AUTH_TOKEN}
      - DASH0_DATASET=${DASH0_DATASET}

  frontend:
    build: ./frontend
    ports: ["3000:3000"]
    environment:
      - NEXT_PUBLIC_API_URL=http://localhost:8080
```

Or run both natively on the Mac:
- `go run ./cmd/migrator` (port 8080)
- `cd frontend && npm run dev` (port 3000)

### 5.2 MCP Server Management

The Go orchestration service manages MCP server lifecycle:

```go
// internal/mcp/client.go
type MCPClient struct {
    cmd     *exec.Cmd
    stdin   io.WriteCloser
    stdout  io.ReadCloser
    // JSON-RPC over stdio
}

func NewMCPClient(binaryPath string, args ...string) (*MCPClient, error) {
    // Spawn the MCP server process
    // Initialize JSON-RPC transport
    // Call initialize handshake
}

func (c *MCPClient) CallTool(name string, args map[string]interface{}) (json.RawMessage, error) {
    // Send tools/call JSON-RPC request
    // Wait for response
    // Return result content
}
```

The orchestration service spawns both MCP servers on startup, maintains health checks, and restarts them if they crash.

---

## 6. Implementation Phases

### Phase 1: Go Service Foundation (Est. 2-3 sessions)
1. Scaffold Go project with `chi` router
2. Implement MCP client (JSON-RPC over stdio)
3. Wire up Kibana MCP client: `ListDashboards`, `GetDashboard`, `GetDataView`
4. Wire up Dash0 MCP client: `CreateDashboard`, `UpdateDashboard`, `GetDashboard`
5. Build REST API endpoints for source listing
6. Test: Can list Kibana dashboards via `GET /api/source/dashboards`

### Phase 2: Dashboard Conversion Engine (Est. 2-3 sessions)
1. Implement `fieldmap.go` with full OTel → PromQL label mapping
2. Implement `promql.go` — KQL parser, aggregation mapper
3. Implement `dashboard.go` — Lens panel → Perses CRD converter
4. Implement `layout.go` — auto grid layout calculator
5. Implement `workflow/migrate_dashboard.go` — create→update→verify
6. Add preview endpoint: `GET /api/source/dashboards/:id/preview`
7. Test: Convert a real Kibana dashboard and verify Perses CRD is valid

### Phase 3: Frontend Shell (Est. 2-3 sessions)
1. Scaffold Next.js 15 project with Tailwind 4
2. Build layout: header bar, sidebar, canvas area, status bar
3. Implement connection management (header pills + popovers)
4. Build ResourceNav with item listing from API
5. Build EmptyState and selection management
6. Verify: Can see Kibana dashboards listed in the sidebar

### Phase 4: Frontend Preview + Migration Flow (Est. 2-3 sessions)
1. Build PreviewPane with source/destination split view
2. Implement PanelCard rendering for each visualization type
3. Build MigrationTracker with SSE integration
4. Implement SSE endpoint in Go service
5. Wire up full migration flow: select → preview → migrate → track → complete
6. Add confirmation dialog, error handling, retry logic

### Phase 5: Alert Migration (Est. 2 sessions)
1. Implement Kibana alert listing + detail endpoints in Go
2. Implement `alert.go` converter for `.es-query`, `.index-threshold`, `custom_threshold`
3. Wire up Dash0 `CreateCheckRule` MCP client
4. Add alert items to sidebar, preview, and migration flow
5. Test: Migrate a real Kibana alert rule to Dash0

### Phase 6: Polish & Edge Cases (Est. 1-2 sessions)
1. Conflict detection (already-migrated items)
2. Re-migration with overwrite
3. Error recovery and partial migration handling
4. Keyboard shortcuts (Ctrl+A select all, Enter to migrate)
5. Animations: migration progress, connection pulse, state transitions
6. Dark mode refinements, responsive breakpoints

---

## 7. Claude Code Handoff Notes

### What exists today
- Two Go MCP servers (Kibana + Dash0) — fully functional, tested
- `migrate-to-dash0.md` — complete conversion logic, mapping tables, hard-won lessons
- Working Claude Code `/commands` workflow for dashboard migration

### What to build
- Everything in this document: Go orchestration service + Next.js frontend
- The conversion logic from `migrate-to-dash0.md` must be ported to Go with strong typing and unit tests — that file IS the specification

### Key gotchas to encode
- `dash0_dashboards_create` silently drops `layouts` — the create→update→verify pattern is mandatory
- `otel_span_status_code` values are title-case (`"Error"` not `"ERROR"`)
- Use `__name__` selector syntax, not `otel_metric_name`
- Duration in seconds, multiply by 1000 for ms display
- `$__rate_interval` for all rate functions
- `seriesNameFormat` must be set on every query
- Non-existent labels (`span_name`, `otel_span_kind`) — warn and remap
- Metadata name must be kebab-case

### Testing strategy
- Use real Kibana dashboard JSON as test fixtures (export from your cluster)
- Table-driven tests in Go for each conversion pattern
- Golden file tests: input Kibana JSON → expected Perses CRD JSON
- Integration test: full workflow against live Kibana + Dash0 (gated behind build tag)
