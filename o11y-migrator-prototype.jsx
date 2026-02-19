import { useState, useEffect, useCallback } from "react";

// ─── Mock Data ───────────────────────────────────────────────────────
const MOCK_DASHBOARDS = [
  { id: "d1", name: "Service Overview", panels: 6, modified: "2h ago", migrated: false },
  { id: "d2", name: "Error Rates & Alerts", panels: 4, modified: "1d ago", migrated: false },
  { id: "d3", name: "Latency Deep Dive", panels: 8, modified: "3d ago", migrated: false },
  { id: "d4", name: "Log Volume Analysis", panels: 3, modified: "1w ago", migrated: false },
  { id: "d5", name: "RPC Service Matrix", panels: 5, modified: "2w ago", migrated: false },
];

const MOCK_ALERTS = [
  { id: "a1", name: "High Error Rate", type: ".es-query", enabled: true, interval: "1m" },
  { id: "a2", name: "P99 Latency Breach", type: ".index-threshold", enabled: true, interval: "5m" },
  { id: "a3", name: "Log Spike Detection", type: "custom_threshold", enabled: false, interval: "1m" },
  { id: "a4", name: "Service Degradation", type: ".es-query", enabled: true, interval: "1m" },
  { id: "a5", name: "5xx Surge", type: ".index-threshold", enabled: true, interval: "30s" },
  { id: "a6", name: "Pod Restart Loop", type: "custom_threshold", enabled: true, interval: "1m" },
  { id: "a7", name: "Throughput Drop", type: ".es-query", enabled: false, interval: "5m" },
];

const MOCK_PREVIEW = {
  source: {
    title: "Service Overview",
    panelCount: 6,
    dataViews: 2,
    panels: [
      { idx: 0, type: "lnsXY", subType: "line", label: "Request Rate by Service", metric: "count", groupBy: "service.name", filter: null },
      { idx: 1, type: "lnsMetric", subType: null, label: "Total Services", metric: "unique_count", groupBy: "service.name", filter: null },
      { idx: 2, type: "lnsMetric", subType: null, label: "Error Count (1h)", metric: "count", groupBy: null, filter: 'status: "error"' },
      { idx: 3, type: "lnsPie", subType: "donut", label: "Status Code Distribution", metric: "count", groupBy: "otel_span_status_code", filter: null },
      { idx: 4, type: "lnsXY", subType: "bar", label: "P99 Latency by Service", metric: "percentile(99)", groupBy: "service.name", filter: null },
      { idx: 5, type: "lnsDatatable", subType: null, label: "Top Routes by Volume", metric: "count", groupBy: "http.route", filter: null },
    ],
    warnings: [{ panelIdx: 5, field: "http.route", message: "High cardinality — added http_route!=\"\" filter" }],
  },
  destination: {
    title: "Service Overview",
    panelCount: 6,
    layouts: 1,
    panels: [
      { idx: 0, type: "TimeSeriesChart", label: "Request Rate by Service", query: 'sum by (service_name) (rate({__name__="dash0.spans"}[$__rate_interval]))' },
      { idx: 1, type: "StatChart", label: "Total Services", query: 'count(count by (service_name) ({__name__="dash0.spans"}))' },
      { idx: 2, type: "StatChart", label: "Error Count (1h)", query: 'sum(rate({__name__="dash0.spans", otel_span_status_code="Error"}[$__rate_interval])) * 3600' },
      { idx: 3, type: "PieChart", label: "Status Code Distribution", query: 'sum by (otel_span_status_code) (rate({__name__="dash0.spans"}[$__rate_interval]))' },
      { idx: 4, type: "TimeSeriesChart", label: "P99 Latency by Service", query: "histogram_quantile(0.99, sum by (service_name, le) (rate(dash0_spans_duration_bucket[$__rate_interval]))) * 1000" },
      { idx: 5, type: "TimeSeriesTable", label: "Top Routes by Volume", query: 'sum by (service_name, http_route) (rate({__name__="dash0.spans", http_route!=""}[$__rate_interval]))' },
    ],
  },
};

const MIGRATION_STEPS = ["converting", "creating", "updating", "verifying"];

// ─── Icons (inline SVGs) ─────────────────────────────────────────────
const DashboardIcon = () => (
  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
    <rect x="3" y="3" width="7" height="7" rx="1" />
    <rect x="14" y="3" width="7" height="7" rx="1" />
    <rect x="3" y="14" width="7" height="7" rx="1" />
    <rect x="14" y="14" width="7" height="7" rx="1" />
  </svg>
);

const AlertIcon = () => (
  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
    <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9" />
    <path d="M13.73 21a2 2 0 0 1-3.46 0" />
  </svg>
);

const CheckIcon = () => (
  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5">
    <polyline points="20 6 9 17 4 12" />
  </svg>
);

const ArrowIcon = () => (
  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
    <line x1="5" y1="12" x2="19" y2="12" />
    <polyline points="12 5 19 12 12 19" />
  </svg>
);

const SpinnerIcon = ({ size = 14 }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" style={{ animation: "spin 1s linear infinite" }}>
    <path d="M21 12a9 9 0 1 1-6.219-8.56" />
  </svg>
);

const WarningIcon = () => (
  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="#FFB020" strokeWidth="2">
    <path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z" />
    <line x1="12" y1="9" x2="12" y2="13" />
    <line x1="12" y1="17" x2="12.01" y2="17" />
  </svg>
);

const ExternalLinkIcon = () => (
  <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
    <path d="M18 13v6a2 2 0 01-2 2H5a2 2 0 01-2-2V8a2 2 0 012-2h6" />
    <polyline points="15 3 21 3 21 9" />
    <line x1="10" y1="14" x2="21" y2="3" />
  </svg>
);

// ─── Utility ──────────────────────────────────────────────────────────
const typeColor = (t) => {
  const m = { TimeSeriesChart: "#4FC3F7", StatChart: "#CE93D8", PieChart: "#FFB74D", TimeSeriesTable: "#81C784", GaugeChart: "#F06292" };
  return m[t] || "#90A4AE";
};

const lensTypeLabel = (t) => {
  const m = { lnsXY: "XY Chart", lnsMetric: "Metric", lnsPie: "Pie/Donut", lnsDatatable: "Data Table", lnsGauge: "Gauge" };
  return m[t] || t;
};

// ─── Main App ─────────────────────────────────────────────────────────
export default function App() {
  const [activeTab, setActiveTab] = useState("dashboards");
  const [selected, setSelected] = useState(new Set());
  const [previewId, setPreviewId] = useState(null);
  const [migrationState, setMigrationState] = useState("idle"); // idle | running | complete
  const [migrationItems, setMigrationItems] = useState([]);
  const [connections, setConnections] = useState({ kibana: "connected", dash0: "connected" });

  const items = activeTab === "dashboards" ? MOCK_DASHBOARDS : MOCK_ALERTS;

  const toggleSelect = (id) => {
    setSelected((prev) => {
      const next = new Set(prev);
      next.has(id) ? next.delete(id) : next.add(id);
      return next;
    });
  };

  const selectAll = () => {
    const allIds = items.map((i) => i.id);
    const allSelected = allIds.every((id) => selected.has(id));
    if (allSelected) {
      setSelected((prev) => {
        const next = new Set(prev);
        allIds.forEach((id) => next.delete(id));
        return next;
      });
    } else {
      setSelected((prev) => {
        const next = new Set(prev);
        allIds.forEach((id) => next.add(id));
        return next;
      });
    }
  };

  const selectedCount = items.filter((i) => selected.has(i.id)).length;

  // ─── Simulated Migration ──────────────────────────────────────────
  const startMigration = useCallback(() => {
    const toMigrate = items.filter((i) => selected.has(i.id));
    setMigrationState("running");
    setPreviewId(null);

    const initial = toMigrate.map((item) => ({
      id: item.id,
      name: item.name,
      type: activeTab === "dashboards" ? "Dashboard" : "Check Rule",
      status: "pending",
      step: null,
      dash0Id: null,
    }));
    setMigrationItems(initial);

    let idx = 0;
    const processNext = () => {
      if (idx >= initial.length) {
        setMigrationState("complete");
        return;
      }

      const currentIdx = idx;
      let stepIdx = 0;

      setMigrationItems((prev) => prev.map((item, i) => (i === currentIdx ? { ...item, status: "running", step: MIGRATION_STEPS[0] } : item)));

      const advanceStep = () => {
        stepIdx++;
        if (stepIdx >= MIGRATION_STEPS.length) {
          const dash0Id = `api-${Math.random().toString(36).substring(2, 6)}`;
          setMigrationItems((prev) =>
            prev.map((item, i) =>
              i === currentIdx
                ? { ...item, status: currentIdx === 2 ? "warning" : "success", step: "done", dash0Id, warningMsg: currentIdx === 2 ? "1 panel used unmappable field" : null }
                : item
            )
          );
          idx++;
          setTimeout(processNext, 400);
        } else {
          setMigrationItems((prev) => prev.map((item, i) => (i === currentIdx ? { ...item, step: MIGRATION_STEPS[stepIdx] } : item)));
          setTimeout(advanceStep, 500 + Math.random() * 600);
        }
      };

      setTimeout(advanceStep, 600 + Math.random() * 400);
    };

    setTimeout(processNext, 300);
  }, [items, selected, activeTab]);

  const resetMigration = () => {
    setMigrationState("idle");
    setMigrationItems([]);
    setSelected(new Set());
  };

  const completedCount = migrationItems.filter((i) => i.status === "success" || i.status === "warning").length;
  const warningCount = migrationItems.filter((i) => i.status === "warning").length;
  const failedCount = migrationItems.filter((i) => i.status === "error").length;

  return (
    <div
      style={{
        background: "#0C0E14",
        color: "#E8ECF4",
        fontFamily: "'IBM Plex Sans', -apple-system, sans-serif",
        height: "100vh",
        display: "flex",
        flexDirection: "column",
        overflow: "hidden",
      }}
    >
      <style>{`
        @import url('https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@300;400;500;600&family=JetBrains+Mono:wght@400;500;600;700&display=swap');
        
        @keyframes spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }
        @keyframes pulse { 0%, 100% { opacity: 0.4; } 50% { opacity: 1; } }
        @keyframes slideIn { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: translateY(0); } }
        @keyframes flowRight {
          0% { background-position: 0% 50%; }
          100% { background-position: 200% 50%; }
        }
        @keyframes progressPulse {
          0%, 100% { box-shadow: 0 0 8px rgba(0,212,170,0.3); }
          50% { box-shadow: 0 0 16px rgba(0,212,170,0.6); }
        }
        
        ::-webkit-scrollbar { width: 6px; }
        ::-webkit-scrollbar-track { background: transparent; }
        ::-webkit-scrollbar-thumb { background: #2A2F40; border-radius: 3px; }
        ::-webkit-scrollbar-thumb:hover { background: #3A4060; }
        
        * { box-sizing: border-box; margin: 0; padding: 0; }
      `}</style>

      {/* ─── Header ─────────────────────────────────────────────── */}
      <header
        style={{
          height: 56,
          borderBottom: "1px solid #1C2030",
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          padding: "0 20px",
          flexShrink: 0,
          background: "linear-gradient(180deg, #10131A 0%, #0C0E14 100%)",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
          <div
            style={{
              width: 28,
              height: 28,
              borderRadius: 6,
              background: "linear-gradient(135deg, #F04E98, #00D4AA)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              fontSize: 14,
              fontWeight: 700,
            }}
          >
            ⬡
          </div>
          <span style={{ fontFamily: "'JetBrains Mono'", fontWeight: 700, fontSize: 15, letterSpacing: "-0.02em" }}>O11y Migrator</span>
          <span style={{ fontSize: 11, color: "#7A82A0", fontFamily: "'JetBrains Mono'", background: "#141720", padding: "2px 8px", borderRadius: 4, marginLeft: 4 }}>v0.1</span>
        </div>

        <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
          <div
            style={{
              display: "flex",
              alignItems: "center",
              gap: 2,
              padding: "6px 14px",
              borderRadius: 6,
              background: "#141720",
              border: "1px solid #2A2F40",
              fontSize: 13,
              fontWeight: 500,
              cursor: "pointer",
            }}
          >
            <div style={{ width: 7, height: 7, borderRadius: "50%", background: connections.kibana === "connected" ? "#F04E98" : "#FF4D6A", marginRight: 6 }} />
            <span style={{ fontFamily: "'JetBrains Mono'", fontSize: 12 }}>Kibana</span>
          </div>

          <div style={{ color: "#2A2F40", display: "flex", alignItems: "center" }}>
            <div
              style={{
                width: 48,
                height: 2,
                background: migrationState === "running" ? "linear-gradient(90deg, #F04E98, #00D4AA, #F04E98)" : "linear-gradient(90deg, #F04E98, #00D4AA)",
                backgroundSize: migrationState === "running" ? "200% 100%" : "100% 100%",
                animation: migrationState === "running" ? "flowRight 1.5s linear infinite" : "none",
                borderRadius: 1,
              }}
            />
            <ArrowIcon />
          </div>

          <div
            style={{
              display: "flex",
              alignItems: "center",
              gap: 2,
              padding: "6px 14px",
              borderRadius: 6,
              background: "#141720",
              border: "1px solid #2A2F40",
              fontSize: 13,
              fontWeight: 500,
              cursor: "pointer",
            }}
          >
            <div style={{ width: 7, height: 7, borderRadius: "50%", background: connections.dash0 === "connected" ? "#00D4AA" : "#FF4D6A", marginRight: 6 }} />
            <span style={{ fontFamily: "'JetBrains Mono'", fontSize: 12 }}>Dash0</span>
          </div>
        </div>

        <div style={{ width: 120 }} />
      </header>

      {/* ─── Body ──────────────────────────────────────────────── */}
      <div style={{ display: "flex", flex: 1, overflow: "hidden" }}>
        {/* ─── Sidebar ─────────────────────────────────────────── */}
        <aside
          style={{
            width: 300,
            borderRight: "1px solid #1C2030",
            display: "flex",
            flexDirection: "column",
            flexShrink: 0,
            background: "#0A0C12",
          }}
        >
          {/* Resource Tabs */}
          <div style={{ display: "flex", gap: 1, padding: "12px 12px 0" }}>
            {[
              { key: "dashboards", label: "Dashboards", icon: <DashboardIcon />, count: MOCK_DASHBOARDS.length, accent: "#F04E98" },
              { key: "alerts", label: "Alerts", icon: <AlertIcon />, count: MOCK_ALERTS.length, accent: "#F04E98" },
            ].map((tab) => (
              <button
                key={tab.key}
                onClick={() => {
                  setActiveTab(tab.key);
                  setPreviewId(null);
                }}
                style={{
                  flex: 1,
                  padding: "10px 12px",
                  borderRadius: 8,
                  border: activeTab === tab.key ? `1px solid ${tab.accent}44` : "1px solid transparent",
                  background: activeTab === tab.key ? `${tab.accent}10` : "transparent",
                  color: activeTab === tab.key ? "#E8ECF4" : "#7A82A0",
                  cursor: "pointer",
                  display: "flex",
                  alignItems: "center",
                  gap: 8,
                  fontSize: 13,
                  fontWeight: 500,
                  fontFamily: "'IBM Plex Sans'",
                  transition: "all 0.15s ease",
                }}
              >
                {tab.icon}
                {tab.label}
                <span
                  style={{
                    marginLeft: "auto",
                    background: activeTab === tab.key ? `${tab.accent}25` : "#1C2030",
                    color: activeTab === tab.key ? tab.accent : "#7A82A0",
                    padding: "1px 7px",
                    borderRadius: 10,
                    fontSize: 11,
                    fontFamily: "'JetBrains Mono'",
                    fontWeight: 600,
                  }}
                >
                  {tab.count}
                </span>
              </button>
            ))}
          </div>

          {/* Select controls */}
          <div style={{ padding: "12px 16px 8px", display: "flex", alignItems: "center", justifyContent: "space-between" }}>
            <span style={{ fontSize: 11, color: "#7A82A0", textTransform: "uppercase", fontWeight: 600, letterSpacing: "0.06em", fontFamily: "'JetBrains Mono'" }}>
              Source Items
            </span>
            <button
              onClick={selectAll}
              style={{
                background: "none",
                border: "none",
                color: "#F04E98",
                fontSize: 11,
                cursor: "pointer",
                fontFamily: "'JetBrains Mono'",
                fontWeight: 500,
                padding: "2px 6px",
                borderRadius: 4,
              }}
            >
              {items.every((i) => selected.has(i.id)) ? "Deselect all" : "Select all"}
            </button>
          </div>

          {/* Item List */}
          <div style={{ flex: 1, overflowY: "auto", padding: "0 8px" }}>
            {items.map((item) => {
              const isSelected = selected.has(item.id);
              const isPreviewing = previewId === item.id;
              const migrated = migrationItems.find((mi) => mi.id === item.id);
              const migratedSuccess = migrated && (migrated.status === "success" || migrated.status === "warning");

              return (
                <div
                  key={item.id}
                  style={{
                    display: "flex",
                    alignItems: "center",
                    gap: 10,
                    padding: "8px 10px",
                    borderRadius: 6,
                    cursor: "pointer",
                    background: isPreviewing ? "#1C203080" : "transparent",
                    borderLeft: isPreviewing ? "2px solid #F04E98" : "2px solid transparent",
                    transition: "all 0.1s ease",
                    marginBottom: 2,
                  }}
                  onClick={() => migrationState === "idle" && setPreviewId(isPreviewing ? null : item.id)}
                >
                  {/* Checkbox */}
                  <div
                    onClick={(e) => {
                      e.stopPropagation();
                      if (migrationState === "idle") toggleSelect(item.id);
                    }}
                    style={{
                      width: 18,
                      height: 18,
                      borderRadius: 4,
                      border: isSelected ? "none" : "1.5px solid #2A2F40",
                      background: isSelected ? "#F04E98" : "transparent",
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "center",
                      flexShrink: 0,
                      transition: "all 0.1s ease",
                    }}
                  >
                    {isSelected && <CheckIcon />}
                  </div>

                  {/* Name + Meta */}
                  <div style={{ flex: 1, minWidth: 0 }}>
                    <div style={{ fontSize: 13, fontWeight: 500, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{item.name}</div>
                    <div style={{ fontSize: 11, color: "#7A82A0", fontFamily: "'JetBrains Mono'", marginTop: 1 }}>
                      {item.panels ? `${item.panels} panels` : `${item.type} · ${item.interval}`}
                      {item.enabled === false && <span style={{ color: "#FFB020", marginLeft: 6 }}>disabled</span>}
                    </div>
                  </div>

                  {/* Status indicator */}
                  {migratedSuccess && (
                    <div
                      style={{
                        width: 20,
                        height: 20,
                        borderRadius: "50%",
                        background: migrated.status === "warning" ? "#FFB02020" : "#00D4AA20",
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "center",
                        color: migrated.status === "warning" ? "#FFB020" : "#00D4AA",
                      }}
                    >
                      {migrated.status === "warning" ? <WarningIcon /> : <CheckIcon />}
                    </div>
                  )}
                  {migrated && migrated.status === "running" && (
                    <div style={{ color: "#00D4AA" }}>
                      <SpinnerIcon />
                    </div>
                  )}
                </div>
              );
            })}
          </div>

          {/* Migrate Button */}
          <div style={{ padding: 12, borderTop: "1px solid #1C2030" }}>
            {migrationState === "idle" && (
              <button
                onClick={startMigration}
                disabled={selectedCount === 0}
                style={{
                  width: "100%",
                  padding: "12px 16px",
                  borderRadius: 8,
                  border: "none",
                  background: selectedCount > 0 ? "linear-gradient(135deg, #00D4AA, #00B894)" : "#1C2030",
                  color: selectedCount > 0 ? "#0C0E14" : "#7A82A0",
                  fontSize: 14,
                  fontWeight: 600,
                  fontFamily: "'IBM Plex Sans'",
                  cursor: selectedCount > 0 ? "pointer" : "not-allowed",
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "center",
                  gap: 8,
                  transition: "all 0.2s ease",
                  boxShadow: selectedCount > 0 ? "0 4px 16px rgba(0,212,170,0.25)" : "none",
                }}
              >
                <span style={{ fontSize: 16 }}>▶</span>
                Migrate Selected{selectedCount > 0 ? ` (${selectedCount})` : ""}
              </button>
            )}
            {migrationState === "running" && (
              <div style={{ textAlign: "center", padding: "10px 0" }}>
                <div style={{ display: "flex", alignItems: "center", justifyContent: "center", gap: 8, color: "#00D4AA", fontSize: 14, fontWeight: 500 }}>
                  <SpinnerIcon size={16} />
                  Migrating...
                </div>
              </div>
            )}
            {migrationState === "complete" && (
              <button
                onClick={resetMigration}
                style={{
                  width: "100%",
                  padding: "12px 16px",
                  borderRadius: 8,
                  border: "1px solid #2A2F40",
                  background: "transparent",
                  color: "#E8ECF4",
                  fontSize: 14,
                  fontWeight: 500,
                  fontFamily: "'IBM Plex Sans'",
                  cursor: "pointer",
                }}
              >
                ← Start New Migration
              </button>
            )}
          </div>
        </aside>

        {/* ─── Canvas ──────────────────────────────────────────── */}
        <main style={{ flex: 1, overflow: "auto", background: "#0C0E14" }}>
          {migrationState === "idle" && !previewId && <EmptyState dashCount={MOCK_DASHBOARDS.length} alertCount={MOCK_ALERTS.length} />}
          {migrationState === "idle" && previewId && <PreviewPane preview={MOCK_PREVIEW} />}
          {(migrationState === "running" || migrationState === "complete") && (
            <MigrationTracker items={migrationItems} isComplete={migrationState === "complete"} completedCount={completedCount} warningCount={warningCount} failedCount={failedCount} />
          )}
        </main>
      </div>

      {/* ─── Status Bar ────────────────────────────────────────── */}
      <footer
        style={{
          height: 32,
          borderTop: "1px solid #1C2030",
          display: "flex",
          alignItems: "center",
          padding: "0 16px",
          fontSize: 11,
          color: "#7A82A0",
          fontFamily: "'JetBrains Mono'",
          gap: 20,
          flexShrink: 0,
          background: "#0A0C12",
        }}
      >
        <span>
          <span style={{ color: connections.kibana === "connected" ? "#F04E98" : "#FF4D6A" }}>●</span> Kibana: connected (8.17.0)
        </span>
        <span style={{ color: "#2A2F40" }}>│</span>
        <span>
          <span style={{ color: connections.dash0 === "connected" ? "#00D4AA" : "#FF4D6A" }}>●</span> Dash0: connected
        </span>
        <span style={{ color: "#2A2F40" }}>│</span>
        <span>{migrationState === "running" ? "Migration in progress..." : migrationState === "complete" ? "Migration complete" : "Ready"}</span>
      </footer>
    </div>
  );
}

// ─── Empty State ──────────────────────────────────────────────────────
function EmptyState({ dashCount, alertCount }) {
  return (
    <div style={{ display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", height: "100%", gap: 16, padding: 40 }}>
      <div style={{ display: "flex", alignItems: "center", gap: 16, opacity: 0.4 }}>
        <div style={{ width: 48, height: 48, borderRadius: 12, background: "#F04E9815", border: "1px solid #F04E9830", display: "flex", alignItems: "center", justifyContent: "center" }}>
          <span style={{ fontSize: 22 }}>K</span>
        </div>
        <div style={{ display: "flex", alignItems: "center", gap: 4, color: "#2A2F40" }}>
          <div style={{ width: 32, height: 1, background: "#2A2F40" }} />
          <ArrowIcon />
        </div>
        <div style={{ width: 48, height: 48, borderRadius: 12, background: "#00D4AA15", border: "1px solid #00D4AA30", display: "flex", alignItems: "center", justifyContent: "center" }}>
          <span style={{ fontSize: 22 }}>D</span>
        </div>
      </div>
      <div style={{ textAlign: "center" }}>
        <div style={{ fontSize: 16, fontWeight: 500, color: "#7A82A0" }}>Select items to preview or migrate</div>
        <div style={{ fontSize: 13, color: "#4A5070", marginTop: 6, fontFamily: "'JetBrains Mono'" }}>
          {dashCount} dashboards · {alertCount} alerts available
        </div>
      </div>
    </div>
  );
}

// ─── Preview Pane ─────────────────────────────────────────────────────
function PreviewPane({ preview }) {
  const [showJson, setShowJson] = useState(false);

  return (
    <div style={{ padding: 24, maxWidth: 1200, animation: "slideIn 0.2s ease" }}>
      <div style={{ fontSize: 11, fontFamily: "'JetBrains Mono'", color: "#7A82A0", textTransform: "uppercase", letterSpacing: "0.08em", marginBottom: 16, fontWeight: 600 }}>
        Conversion Preview
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 20 }}>
        {/* Source */}
        <div>
          <div
            style={{
              background: "#141720",
              borderRadius: 10,
              border: "1px solid #2A2F40",
              borderLeft: "3px solid #F04E98",
              overflow: "hidden",
            }}
          >
            <div style={{ padding: "14px 18px", borderBottom: "1px solid #1C2030", display: "flex", alignItems: "center", justifyContent: "space-between" }}>
              <div>
                <div style={{ fontSize: 10, color: "#F04E98", fontFamily: "'JetBrains Mono'", fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.1em", marginBottom: 4 }}>
                  Source · Kibana
                </div>
                <div style={{ fontSize: 16, fontWeight: 600 }}>{preview.source.title}</div>
              </div>
              <div style={{ fontSize: 11, color: "#7A82A0", fontFamily: "'JetBrains Mono'" }}>
                {preview.source.panelCount} panels · {preview.source.dataViews} data views
              </div>
            </div>

            <div style={{ padding: "12px 14px", display: "flex", flexDirection: "column", gap: 8 }}>
              {preview.source.panels.map((panel) => (
                <div key={panel.idx} style={{ background: "#0C0E14", borderRadius: 6, padding: "10px 14px", border: "1px solid #1C2030" }}>
                  <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 6 }}>
                    <span style={{ fontSize: 13, fontWeight: 500 }}>{panel.label}</span>
                    <span
                      style={{
                        fontSize: 10,
                        fontFamily: "'JetBrains Mono'",
                        padding: "2px 8px",
                        borderRadius: 4,
                        background: "#F04E9815",
                        color: "#F04E98",
                      }}
                    >
                      {lensTypeLabel(panel.type)}
                    </span>
                  </div>
                  <div style={{ fontSize: 11, color: "#7A82A0", fontFamily: "'JetBrains Mono'", display: "flex", gap: 12 }}>
                    <span>metric: {panel.metric}</span>
                    {panel.groupBy && <span>group: {panel.groupBy}</span>}
                    {panel.filter && <span style={{ color: "#FFB020" }}>filter: {panel.filter}</span>}
                  </div>
                </div>
              ))}
            </div>

            {preview.source.warnings.length > 0 && (
              <div style={{ padding: "10px 14px", borderTop: "1px solid #1C2030", background: "#FFB02008" }}>
                {preview.source.warnings.map((w, i) => (
                  <div key={i} style={{ display: "flex", alignItems: "flex-start", gap: 8, fontSize: 12, color: "#FFB020" }}>
                    <WarningIcon />
                    <span>
                      Panel {w.panelIdx + 1}: {w.message}
                    </span>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        {/* Destination */}
        <div>
          <div
            style={{
              background: "#141720",
              borderRadius: 10,
              border: "1px solid #2A2F40",
              borderLeft: "3px solid #00D4AA",
              overflow: "hidden",
            }}
          >
            <div style={{ padding: "14px 18px", borderBottom: "1px solid #1C2030", display: "flex", alignItems: "center", justifyContent: "space-between" }}>
              <div>
                <div style={{ fontSize: 10, color: "#00D4AA", fontFamily: "'JetBrains Mono'", fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.1em", marginBottom: 4 }}>
                  Destination · Dash0
                </div>
                <div style={{ fontSize: 16, fontWeight: 600 }}>{preview.destination.title}</div>
              </div>
              <div style={{ fontSize: 11, color: "#7A82A0", fontFamily: "'JetBrains Mono'" }}>
                {preview.destination.panelCount} panels · {preview.destination.layouts} layout
              </div>
            </div>

            <div style={{ padding: "12px 14px", display: "flex", flexDirection: "column", gap: 8 }}>
              {preview.destination.panels.map((panel) => (
                <div key={panel.idx} style={{ background: "#0C0E14", borderRadius: 6, padding: "10px 14px", border: "1px solid #1C2030" }}>
                  <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 6 }}>
                    <span style={{ fontSize: 13, fontWeight: 500 }}>{panel.label}</span>
                    <span
                      style={{
                        fontSize: 10,
                        fontFamily: "'JetBrains Mono'",
                        padding: "2px 8px",
                        borderRadius: 4,
                        background: `${typeColor(panel.type)}20`,
                        color: typeColor(panel.type),
                      }}
                    >
                      {panel.type}
                    </span>
                  </div>
                  <div
                    style={{
                      fontSize: 11,
                      color: "#00D4AA",
                      fontFamily: "'JetBrains Mono'",
                      background: "#00D4AA08",
                      padding: "6px 10px",
                      borderRadius: 4,
                      overflowX: "auto",
                      whiteSpace: "nowrap",
                    }}
                  >
                    {panel.query}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* Actions */}
      <div style={{ display: "flex", alignItems: "center", gap: 12, marginTop: 16 }}>
        <button
          onClick={() => setShowJson(!showJson)}
          style={{
            background: "none",
            border: "1px solid #2A2F40",
            borderRadius: 6,
            padding: "8px 14px",
            color: "#7A82A0",
            fontSize: 12,
            cursor: "pointer",
            fontFamily: "'JetBrains Mono'",
          }}
        >
          {showJson ? "Hide" : "View"} Raw JSON {showJson ? "▴" : "▾"}
        </button>
        <button
          style={{
            background: "none",
            border: "1px solid #2A2F40",
            borderRadius: 6,
            padding: "8px 14px",
            color: "#7A82A0",
            fontSize: 12,
            cursor: "pointer",
            fontFamily: "'JetBrains Mono'",
          }}
        >
          Copy Perses CRD
        </button>
      </div>

      {showJson && (
        <div
          style={{
            marginTop: 12,
            background: "#141720",
            borderRadius: 8,
            border: "1px solid #2A2F40",
            padding: 16,
            fontFamily: "'JetBrains Mono'",
            fontSize: 11,
            color: "#7A82A0",
            maxHeight: 300,
            overflowY: "auto",
            whiteSpace: "pre-wrap",
            lineHeight: 1.6,
            animation: "slideIn 0.15s ease",
          }}
        >
          {JSON.stringify(
            {
              kind: "PersesDashboard",
              metadata: { name: "service-overview" },
              spec: {
                display: { name: "Service Overview" },
                duration: "1h",
                panels: preview.destination.panels.map((p) => ({
                  kind: "Panel",
                  spec: {
                    display: { name: p.label },
                    plugin: { kind: p.type },
                    queries: [{ spec: { plugin: { spec: { query: p.query } } } }],
                  },
                })),
              },
            },
            null,
            2
          )}
        </div>
      )}
    </div>
  );
}

// ─── Migration Tracker ────────────────────────────────────────────────
function MigrationTracker({ items, isComplete, completedCount, warningCount, failedCount }) {
  const total = items.length;
  const progress = total > 0 ? (completedCount / total) * 100 : 0;

  return (
    <div style={{ padding: 24, maxWidth: 800, animation: "slideIn 0.2s ease" }}>
      <div style={{ fontSize: 11, fontFamily: "'JetBrains Mono'", color: "#7A82A0", textTransform: "uppercase", letterSpacing: "0.08em", marginBottom: 16, fontWeight: 600 }}>
        Migration Progress
      </div>

      {/* Progress Bar */}
      <div style={{ marginBottom: 24 }}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", marginBottom: 8 }}>
          <span style={{ fontSize: 16, fontWeight: 600 }}>{isComplete ? "Migration complete" : `Migrating ${total} items...`}</span>
          <span style={{ fontFamily: "'JetBrains Mono'", fontSize: 13, color: "#7A82A0" }}>
            {completedCount}/{total}
          </span>
        </div>
        <div style={{ height: 4, background: "#1C2030", borderRadius: 2, overflow: "hidden" }}>
          <div
            style={{
              height: "100%",
              width: `${progress}%`,
              background: "linear-gradient(90deg, #00D4AA, #00B894)",
              borderRadius: 2,
              transition: "width 0.4s ease",
              animation: !isComplete ? "progressPulse 2s ease infinite" : "none",
            }}
          />
        </div>
      </div>

      {/* Items */}
      <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
        {items.map((item, i) => (
          <div
            key={item.id}
            style={{
              background: "#141720",
              borderRadius: 8,
              border: `1px solid ${item.status === "error" ? "#FF4D6A30" : item.status === "warning" ? "#FFB02030" : item.status === "success" ? "#00D4AA20" : "#1C2030"}`,
              padding: "14px 18px",
              animation: `slideIn 0.2s ease ${i * 0.05}s both`,
            }}
          >
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
              <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
                {/* Status Icon */}
                <div
                  style={{
                    width: 28,
                    height: 28,
                    borderRadius: 6,
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "center",
                    background: item.status === "success" ? "#00D4AA15" : item.status === "warning" ? "#FFB02015" : item.status === "error" ? "#FF4D6A15" : "#1C2030",
                    color: item.status === "success" ? "#00D4AA" : item.status === "warning" ? "#FFB020" : item.status === "error" ? "#FF4D6A" : "#7A82A0",
                  }}
                >
                  {item.status === "success" && <CheckIcon />}
                  {item.status === "warning" && <WarningIcon />}
                  {item.status === "running" && <SpinnerIcon />}
                  {item.status === "pending" && <span style={{ fontSize: 10 }}>●</span>}
                </div>

                <div>
                  <div style={{ fontSize: 14, fontWeight: 500 }}>{item.name}</div>
                  <div style={{ fontSize: 11, color: "#7A82A0", fontFamily: "'JetBrains Mono'", marginTop: 2 }}>
                    {item.type}
                    {item.status === "running" && item.step && <span style={{ color: "#00D4AA", marginLeft: 8 }}>→ {item.step}</span>}
                    {item.warningMsg && <span style={{ color: "#FFB020", marginLeft: 8 }}>⚠ {item.warningMsg}</span>}
                  </div>
                </div>
              </div>

              <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
                {item.dash0Id && (
                  <>
                    <span style={{ fontSize: 11, color: "#7A82A0", fontFamily: "'JetBrains Mono'" }}>{item.dash0Id}</span>
                    <a
                      href="#"
                      style={{
                        display: "flex",
                        alignItems: "center",
                        gap: 4,
                        fontSize: 11,
                        color: "#00D4AA",
                        textDecoration: "none",
                        fontFamily: "'JetBrains Mono'",
                        padding: "4px 10px",
                        borderRadius: 4,
                        background: "#00D4AA10",
                      }}
                    >
                      Open in Dash0 <ExternalLinkIcon />
                    </a>
                  </>
                )}
              </div>
            </div>

            {/* Step Progress (for running items) */}
            {item.status === "running" && (
              <div style={{ display: "flex", gap: 4, marginTop: 10, marginLeft: 40 }}>
                {MIGRATION_STEPS.map((step, si) => {
                  const currentStepIdx = MIGRATION_STEPS.indexOf(item.step);
                  const isActive = si === currentStepIdx;
                  const isDone = si < currentStepIdx;
                  return (
                    <div key={step} style={{ flex: 1, display: "flex", flexDirection: "column", gap: 4 }}>
                      <div style={{ height: 3, borderRadius: 2, background: isDone ? "#00D4AA" : isActive ? "#00D4AA80" : "#1C2030", transition: "background 0.3s ease" }} />
                      <span
                        style={{
                          fontSize: 9,
                          fontFamily: "'JetBrains Mono'",
                          color: isDone ? "#00D4AA" : isActive ? "#00D4AACC" : "#4A5070",
                          textTransform: "uppercase",
                        }}
                      >
                        {step}
                      </span>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        ))}
      </div>

      {/* Summary */}
      {isComplete && (
        <div
          style={{
            marginTop: 20,
            padding: "14px 18px",
            background: "#00D4AA08",
            border: "1px solid #00D4AA20",
            borderRadius: 8,
            display: "flex",
            gap: 20,
            fontSize: 13,
            fontFamily: "'JetBrains Mono'",
            animation: "slideIn 0.3s ease",
          }}
        >
          <span style={{ color: "#00D4AA" }}>✓ {completedCount - warningCount} succeeded</span>
          {warningCount > 0 && <span style={{ color: "#FFB020" }}>⚠ {warningCount} with warnings</span>}
          {failedCount > 0 && <span style={{ color: "#FF4D6A" }}>✕ {failedCount} failed</span>}
        </div>
      )}
    </div>
  );
}
