# O11y Migrator

**Bi-directional observability migration between Kibana and Dash0.**

Dashboards, alert rules, field mappings, PromQL generation — automated, previewed, and streamed in real time.

```
┌─────────────┐                              ┌─────────────┐
│             │    Dashboards + Alerts        │             │
│   Kibana    │  ◄──────────────────────►     │    Dash0    │
│  (Elastic)  │    Lens → Perses CRD         │  (Perses)   │
│             │    .es-query → PromQL         │             │
└──────┬──────┘                              └──────┬──────┘
       │             MCP (stdio)                     │
       ▼                                             ▼
┌──────────────────────────────────────────────────────────┐
│                  Go Orchestration Service                  │
│                                                            │
│  Conversion Engine  ·  Field Mapping  ·  PromQL Builder   │
│  Workflow Manager   ·  SSE Streaming  ·  REST API         │
└────────────────────────────┬─────────────────────────────┘
                             │
                             ▼
┌──────────────────────────────────────────────────────────┐
│                  Next.js Transfer Console                  │
│                                                            │
│  Source ←──── Preview ────→ Destination                    │
│  Selection · Diff View · Migration Tracker                │
└──────────────────────────────────────────────────────────┘
```

---

## Features

### Bi-Directional Migration

| Direction | Dashboards | Alert Rules |
|-----------|-----------|-------------|
| Kibana → Dash0 | Lens panels → Perses CRD panels | `.es-query`, `.index-threshold`, `custom_threshold` → PromQL check rules |
| Dash0 → Kibana | Perses panels → Lens definitions | PromQL expressions → KQL filters + ES query rules |

### Dashboard Conversion

Converts Kibana Lens visualization types to Dash0 Perses panel plugins:

| Kibana Lens | Dash0 Perses | PromQL Pattern |
|-------------|-------------|----------------|
| `lnsXY` (line/bar/area) | `TimeSeriesChart` | `sum by (label) (rate({__name__="dash0.spans"}[$__rate_interval]))` |
| `lnsMetric` | `StatChart` | `sum(rate({...}[$__rate_interval])) * 3600` |
| `lnsPie` (pie/donut) | `PieChart` | `sum by (status) (rate({...}[$__rate_interval]))` |
| `lnsDatatable` | `TimeSeriesTable` | `sum by (a, b) (rate({...}[$__rate_interval]))` |
| `lnsGauge` | `GaugeChart` | context-dependent |

Handles Lens layer columns: `count`, `average`, `percentile`, `unique_count`, `terms`, and `filters` operations.

### Alert Rule Conversion

| Kibana Rule Type | Conversion |
|-----------------|------------|
| `.es-query` | Parses ES query DSL and KQL filters → PromQL label matchers with `increase()` over fixed windows |
| `.index-threshold` | Maps `aggType` (count/avg/p95/p99) → PromQL aggregation functions |
| `observability.rules.custom_threshold` | Each criterion → separate check rule with `by()` grouping |

Threshold comparators: `>`, `>=`, `<`, `<=`, `between`, `notBetween`.

### Field Mapping Engine

Bi-directional OTel ↔ Elastic Common Schema field translation:

| Kibana / ES Field | Dash0 PromQL Label |
|---|---|
| `service.name` | `service_name` |
| `http.response.status_code` | `http_response_status_code` |
| `http.request.method` | `http_request_method` |
| `http.route` | `http_route` |
| `rpc.method` / `rpc.service` | `rpc_method` / `rpc_service` |
| `span.status.code` | `otel_span_status_code` |
| `k8s.deployment.name` | `k8s_deployment_name` |
| `k8s.namespace.name` | `k8s_namespace_name` |
| `k8s.pod.name` | `k8s_pod_name` |
| `event.outcome: failure` | `otel_span_status_code="Error"` (dashboard) / `"ERROR"` (alert) |

Default rule: dots → underscores. Non-existent labels (e.g., `span_name`, `otel_span_kind`) are detected and warned.

### Context-Aware PromQL

The tool generates different PromQL depending on context:

| Context | Metric Selector | Status Code Casing |
|---------|----------------|-------------------|
| Dashboard panels | `{__name__="dash0.spans"}` | Title-case: `"Error"`, `"Ok"` |
| Alert expressions | `{otel_metric_name="dash0.spans"}` | UPPERCASE: `"ERROR"`, `"OK"` |

Available synthetic metrics: `dash0.spans`, `dash0.spans.duration`, `dash0_spans_duration_bucket`, `dash0.logs`, `dash0.span.events`.

### Real-Time Migration Progress

Server-Sent Events stream four event types during migration:

```
event: item_start
data: {"itemId":"otel-service-overview","name":"...","type":"dashboard","step":"converting"}

event: item_progress
data: {"itemId":"otel-service-overview","step":"creating","detail":"POST to Dash0 API"}

event: item_complete
data: {"itemId":"otel-service-overview","status":"success","destId":"api-636fb42e-..."}

event: job_complete
data: {"total":5,"succeeded":4,"warnCount":1,"failed":0}
```

### Dashboard API Workaround

The Dash0 `dashboards_create` API silently drops the `layouts` field. The tool handles this automatically with a **create → update → verify** workflow:

1. `POST` dashboard (panels created, layouts dropped)
2. `PUT` dashboard with same body (layouts persisted)
3. `GET` dashboard to verify `layouts` array is present

---

## Architecture

```
frontend/                          # Next.js 16 + Tailwind 4 + TypeScript
  src/
    app/page.tsx                   # Transfer console — single page app
    components/
      header/                      # Logo, connection pills, direction toggle
      sidebar/                     # Resource tabs, item list, migrate button
      canvas/                      # Preview pane, migration tracker, empty state
      status/                      # Connection status, migration state
    hooks/useMigration.ts          # SSE subscription, simulated fallback
    lib/                           # API client, types, constants

cmd/migrator/main.go               # HTTP server, MCP lifecycle, graceful shutdown

internal/
  api/
    handler.go                     # REST endpoints (12 routes)
    middleware.go                   # CORS, logging, panic recovery

  mcp/
    client.go                      # JSON-RPC over stdio MCP client
    kibana.go                      # Typed Kibana operations (list, get, create)
    dash0.go                       # Typed Dash0 operations (CRUD, query spans/logs)

  convert/
    fieldmap.go                    # Bi-directional field registry + status code maps
    promql.go                      # PromQL builders (rate, histogram, unique count)
    dashboard.go                   # Kibana Lens → Perses CRD converter
    alert.go                       # Kibana rules → Dash0 check rules
    reverse_dashboard.go           # Perses → Kibana Lens (reverse)
    reverse_alert.go               # Dash0 check rules → Kibana rules (reverse)
    layout.go                      # Auto grid layout (24-unit, row-filling)

  model/
    kibana.go                      # Kibana structs (dashboard, panel, rule, data view)
    dash0.go                       # Dash0 structs (Perses CRD, check rule)
    migration.go                   # Job, item, event, preview types

  workflow/
    orchestrator.go                # Job management, deferred SSE event emission
    migrate_dashboard.go           # Fetch → convert → create → update → verify
    migrate_alert.go               # Fetch → convert → create → verify

config/config.go                   # .env file + environment variable configuration
```

### MCP Integration

Communication with Kibana and Dash0 is via **Model Context Protocol (MCP)** — JSON-RPC 2.0 over stdio. The Go service spawns each MCP server binary as a subprocess, passes environment variables for authentication, and performs typed tool calls:

**Kibana MCP tools used:** `kibana_dashboards_list`, `kibana_dashboard_get`, `kibana_dashboard_create`, `kibana_data_view_get`, `kibana_rules_find`, `kibana_rule_get`, `kibana_rule_create`

**Dash0 MCP tools used:** `dash0_dashboards_list`, `dash0_dashboards_get`, `dash0_dashboards_create`, `dash0_dashboards_update`, `dash0_alerting_check_rules_list`, `dash0_alerting_check_rules_get`, `dash0_alerting_check_rules_create`

The MCP content envelope (`{"content": [{"type": "text", "text": "..."}]}`) is automatically unwrapped by the client.

### SSE Pipeline

Migration jobs use a **deferred execution** pattern to prevent race conditions:

1. `POST /api/migrate` creates the job but does **not** start it
2. `GET /api/migrate/{jobId}/stream` subscribes to SSE and **triggers** execution
3. The SSE request's context (which stays alive for the stream duration) is passed to the job executor
4. Events are emitted to a buffered channel (capacity 100) and flushed to the HTTP response writer

This ensures no events are lost between job creation and SSE client connection.

---

## Quick Start

### Frontend Only (Demo Mode)

No backend required — the UI runs standalone with mock data and simulated migration:

```bash
cd frontend
npm install
npm run dev
# → http://localhost:3000
```

### Full Stack

**1. Create a `.env` file** in the project root:

```env
KIBANA_URL=http://localhost:5601
DASH0_AUTH_TOKEN=your-dash0-auth-token
DASH0_REGION=us-west-2
DASH0_DATASET=default
DASH0_MCP_PROFILE=full
DASH0_MCP_CONFIG_DIR=/path/to/dash0-mcp-server/config
```

**2. Start both services:**

```bash
# Terminal 1: Go orchestration service
go run ./cmd/migrator
# → http://localhost:8081

# Terminal 2: Next.js frontend
cd frontend && npm run dev
# → http://localhost:3000
```

### Docker Compose

```bash
export DASH0_AUTH_TOKEN=your-token
export DASH0_DATASET=your-dataset

docker compose up
# → Frontend: http://localhost:3000
# → API:      http://localhost:8081
```

---

## Configuration

Configuration is loaded from a `.env` file in the project root, with environment variables taking precedence:

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `PORT` | `8081` | No | Go service HTTP port |
| `KIBANA_MCP_BINARY` | `kibana-mcp` | No | Path to Kibana MCP server binary |
| `KIBANA_URL` | `http://localhost:5601` | No | Kibana instance URL |
| `DASH0_MCP_BINARY` | `dash0-mcp` | No | Path to Dash0 MCP server binary |
| `DASH0_AUTH_TOKEN` | — | **Yes** | Dash0 API authentication token |
| `DASH0_REGION` | `us-west-2` | No | Dash0 API region |
| `DASH0_DATASET` | `default` | No | Target Dash0 dataset |
| `DASH0_MCP_PROFILE` | `full` | No | Dash0 MCP tool profile |
| `DASH0_MCP_CONFIG_DIR` | — | No | Path to Dash0 MCP config directory |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8081` | No | Go API URL (frontend) |

If MCP binaries are unavailable, the service starts in **mock mode** with warnings logged — the frontend falls back to simulated migration.

---

## REST API

### Source Resources

```
GET  /api/source/dashboards              # List Kibana dashboards
GET  /api/source/dashboards/:id          # Get dashboard detail
GET  /api/source/dashboards/:id/preview  # Convert & preview (no write)
GET  /api/source/alerts                  # List Kibana alert rules
GET  /api/source/alerts/:id              # Get rule detail
GET  /api/source/alerts/:id/preview      # Convert & preview (no write)
```

### Destination Resources

```
GET  /api/destination/dashboards         # List Dash0 dashboards
GET  /api/destination/alerts             # List Dash0 check rules
```

### Migration

```
POST /api/migrate                        # Start migration job
     Body: {
       "direction": "kibana-to-dash0" | "dash0-to-kibana",
       "dashboardIds": ["id1", "id2"],
       "alertIds": ["id3"]
     }
     → {"jobId": "mig-0001"}

GET  /api/migrate/:jobId/stream          # SSE event stream
GET  /api/migrate/:jobId/status          # Poll-based status
GET  /api/health                         # Health check
```

---

## UI Walkthrough

The frontend implements a **transfer console** metaphor — moving signal from one observability system to another.

### Selection

The left sidebar lists dashboards and alerts from the source system. Check items to select them, click names to preview. A filter input narrows long lists. The "Swap Direction" button in the header flips the source and destination.

### Preview

Clicking an item shows a side-by-side split view:

- **Source (pink border)** — Kibana panel breakdown: visualization type, metric, groupBy, filters
- **Destination (teal border)** — Dash0 panel type with generated PromQL query
- **Warnings** — Fields that required remapping or have no equivalent
- **Raw JSON** — Collapsible Perses CRD output

### Migration

The "Migrate Selected" button starts the batch. Each item progresses through four steps:

```
converting → creating → updating → verifying
```

Real-time progress via SSE. Completed items show their Dash0 resource ID with a direct link. Warnings and errors are called out inline.

### Design

Dark industrial theme. Kibana-side accented in pink (`#F04E98`), Dash0-side in teal (`#00D4AA`). Animated flow arrow between source and destination pills during active migration. Typography: JetBrains Mono for code and labels, IBM Plex Sans for body text.

---

## Project Origin

This tool was built from four working artifacts:

| File | What It Is |
|------|-----------|
| `migrate-to-dash0.md` | Claude Code `/command` for Kibana → Dash0 dashboard migration. Contains all conversion logic, mapping tables, PromQL patterns, and hard-won lessons from live testing. |
| `migrate-alerts-to-dash0.md` | Claude Code `/command` for alert rule migration. Contains rule type routing, aggregation mapping, ECS → OTel field translation, and 5 validated production check rules. |
| `o11y-migration-tool-plan.md` | Full architecture and implementation plan. Go service structure, REST API design, SSE event schema, frontend component specs, and phased build plan. |
| `o11y-migrator-prototype.jsx` | Interactive UI prototype. Complete React component with mock data, simulated migration flow, and the industrial dark theme design system. |

The conversion logic from the `/command` files is encoded as typed Go structs and functions in `internal/convert/`. The UI prototype was rebuilt as a proper Next.js application with TypeScript, Tailwind, and real API integration.

---

## Known Constraints

- **Dash0 layouts require create + update** — The Dash0 dashboard create API silently drops the `layouts` field. Handled automatically.
- **No Dash0 check rule delete via MCP** — Unwanted rules must be removed in the Dash0 UI.
- **Span name is not a PromQL label** — `span.name` has too-high cardinality in Dash0. Panels using it are remapped to `http_route` or `rpc_method`.
- **Log severity is often sparse** — Many services write raw stdout without OTel severity. Log panels default to `sum by (service_name)` without severity filters.
- **Status code casing matters** — Dashboard context requires `"Error"` (title-case), alert context requires `"ERROR"` (uppercase). Wrong case silently returns no data.
- **ECS fields have no direct OTel equivalent** — `event.outcome`, `agent.name`, `span.kind` are mapped to closest semantic equivalents with documented gaps.

---

## Development

```bash
# Build Go binary
go build -o migrator ./cmd/migrator

# Build all Go packages (check compilation)
go build ./...

# Run Go service
go run ./cmd/migrator

# Run frontend dev server (hot reload)
cd frontend && npm run dev

# Production build (frontend)
cd frontend && npm run build
```

---

## License

MIT
