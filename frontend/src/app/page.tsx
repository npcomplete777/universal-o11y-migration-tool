"use client";

import { useState, useCallback, useEffect } from "react";
import { HeaderBar } from "@/components/header/HeaderBar";
import { ResourceNav } from "@/components/sidebar/ResourceNav";
import { EmptyState } from "@/components/canvas/EmptyState";
import { PreviewPane } from "@/components/canvas/PreviewPane";
import { MigrationTracker } from "@/components/canvas/MigrationTracker";
import { StatusBar } from "@/components/status/StatusBar";
import { useMigration } from "@/hooks/useMigration";
import { api } from "@/lib/api";
import type { ResourceTab, MigrationDirection, ConnectionStatus } from "@/lib/types";

// Fallback mock data — used when Go API is unreachable
const FALLBACK_DASHBOARDS = [
  { id: "otel-service-overview", name: "OTel Service Overview", panels: 5, modified: "6h ago" },
  { id: "otel-error-analysis", name: "OTel Error Analysis", panels: 5, modified: "6h ago" },
  { id: "otel-infrastructure", name: "OTel Infrastructure", panels: 4, modified: "6h ago" },
  { id: "otel-unified-observability-v3", name: "OTel Unified Observability v3", panels: 11, modified: "4h ago" },
  { id: "otel-unified-observability-v2", name: "OTel Unified Observability v2", panels: 8, modified: "5h ago" },
  { id: "otel-unified-observability", name: "OTel Unified Observability", panels: 6, modified: "5h ago" },
  { id: "sre-golden-signals", name: "SRE Golden Signals", panels: 22, modified: "3h ago" },
  { id: "http-traffic-deep-dive", name: "HTTP Traffic Deep Dive", panels: 22, modified: "3h ago" },
  { id: "network-service-topology", name: "Network & Service Topology", panels: 23, modified: "3h ago" },
  { id: "feature-flags-deployment", name: "Feature Flags & Deployment Intelligence", panels: 21, modified: "3h ago" },
];

const FALLBACK_ALERTS = [
  { id: "b100d459-4471-484a-88f6-5545e197c6e6", name: "High Error Rate", type: ".es-query", enabled: true, interval: "1m" },
  { id: "49957e6b-f5a2-4768-ab4d-b7f7d17ec520", name: "Error Surge (50+ failures in 5min)", type: ".es-query", enabled: true, interval: "1m" },
  { id: "45dd37f0-52c7-438c-9ca8-8fa18ba6de65", name: "P99 Latency Spike", type: ".es-query", enabled: true, interval: "1m" },
  { id: "d5b01b87-e0fe-4955-8b58-207ee0df9baf", name: "Error Budget Burn Rate", type: ".es-query", enabled: true, interval: "5m" },
  { id: "38086cbf-ef42-479b-9362-e7fdfea9aec1", name: "Service Down (zero traces)", type: ".es-query", enabled: true, interval: "5m" },
];

const MOCK_PREVIEW = {
  source: {
    title: "OTel Service Overview",
    panelCount: 5,
    dataViews: 1,
    panels: [
      { idx: 0, type: "lnsXY", subType: "bar_stacked", label: "Request Volume Over Time", metric: "count", groupBy: null, filter: null },
      { idx: 1, type: "lnsXY", subType: "line", label: "HTTP Errors Over Time (4xx/5xx)", metric: "count", groupBy: null, filter: "http.status_code >= 400" },
      { idx: 2, type: "lnsPie", subType: "pie", label: "Requests by Service", metric: "count", groupBy: "service.name", filter: null },
      { idx: 3, type: "lnsPie", subType: "donut", label: "Requests by Span Kind", metric: "count", groupBy: "span.kind", filter: null },
      { idx: 4, type: "lnsDatatable", subType: null, label: "Service Errors (HTTP 4xx/5xx)", metric: "count", groupBy: "service.name, http.status_code", filter: "http.status_code >= 400" },
    ],
    warnings: [{ panelIdx: 3, field: "span.kind", message: "span.kind is not a standard PromQL label — mapped to otel_span_kind" }],
  },
  destination: {
    title: "OTel Service Overview",
    panelCount: 5,
    layouts: 1,
    panels: [
      { idx: 0, type: "TimeSeriesChart", label: "Request Volume Over Time", query: 'sum(rate({__name__="dash0.spans"}[$__rate_interval]))' },
      { idx: 1, type: "TimeSeriesChart", label: "HTTP Errors Over Time (4xx/5xx)", query: 'sum(rate({__name__="dash0.spans", http_response_status_code=~"4..|5.."}[$__rate_interval]))' },
      { idx: 2, type: "PieChart", label: "Requests by Service", query: 'sum by (service_name) (rate({__name__="dash0.spans"}[$__rate_interval]))' },
      { idx: 3, type: "PieChart", label: "Requests by Span Kind", query: 'sum by (otel_span_kind) (rate({__name__="dash0.spans"}[$__rate_interval]))' },
      { idx: 4, type: "TimeSeriesTable", label: "Service Errors (HTTP 4xx/5xx)", query: 'sum by (service_name, http_response_status_code) (rate({__name__="dash0.spans", http_response_status_code=~"4..|5.."}[$__rate_interval]))' },
    ],
  },
};

// Shape adapters: Go API returns {title, panelCount} but sidebar expects {name, panels}
interface APIDashboard { id: string; title: string; panelCount: number; updatedAt?: string }
interface APIAlert { id: string; name: string; type: string; enabled: boolean; interval: string }
interface SidebarDashboard { id: string; name: string; panels: number; modified?: string }

function toSidebarDashboard(d: APIDashboard): SidebarDashboard {
  return { id: d.id, name: d.title, panels: d.panelCount, modified: d.updatedAt };
}

function timeAgo(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  const mins = Math.floor(diff / 60000);
  if (mins < 60) return `${mins}m ago`;
  const hrs = Math.floor(mins / 60);
  if (hrs < 24) return `${hrs}h ago`;
  const days = Math.floor(hrs / 24);
  return `${days}d ago`;
}

export default function Home() {
  const [direction, setDirection] = useState<MigrationDirection>("kibana-to-dash0");
  const [activeTab, setActiveTab] = useState<ResourceTab>("dashboards");
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [previewId, setPreviewId] = useState<string | null>(null);
  const [dashboards, setDashboards] = useState<SidebarDashboard[]>(FALLBACK_DASHBOARDS);
  const [alerts, setAlerts] = useState<APIAlert[]>(FALLBACK_ALERTS);
  const [connections, setConnections] = useState<{ kibana: ConnectionStatus; dash0: ConnectionStatus }>({
    kibana: "reconnecting",
    dash0: "reconnecting",
  });

  // Fetch live data from Go API on mount
  useEffect(() => {
    let cancelled = false;

    async function fetchData() {
      // Check if Go API is reachable at all
      try {
        await api.health();
      } catch {
        console.warn("Go API unreachable, using fallback data");
        setConnections({ kibana: "disconnected", dash0: "disconnected" });
        return;
      }

      if (cancelled) return;

      // Fetch dashboards (Kibana MCP)
      let kibanaOk = false;
      try {
        const apiDashboards = await api.listSourceDashboards();
        const raw = apiDashboards as unknown as APIDashboard[];
        if (raw && raw.length > 0) {
          setDashboards(raw.map((d) => ({
            ...toSidebarDashboard(d),
            modified: d.updatedAt ? timeAgo(d.updatedAt) : undefined,
          })));
          kibanaOk = true;
        }
      } catch {
        console.warn("Kibana MCP not connected, using fallback dashboards");
      }

      // Fetch alerts (also Kibana MCP)
      try {
        const apiAlerts = await api.listSourceAlerts();
        const raw = apiAlerts as unknown as APIAlert[];
        if (raw && raw.length > 0) {
          setAlerts(raw);
          kibanaOk = true;
        }
      } catch {
        console.warn("Kibana MCP alerts not available, using fallback alerts");
      }

      if (cancelled) return;
      setConnections({
        kibana: kibanaOk ? "connected" : "disconnected",
        dash0: "connected", // Dash0 connection verified separately during migration
      });
    }

    fetchData();
    return () => { cancelled = true; };
  }, []);

  const migration = useMigration();
  const items = activeTab === "dashboards" ? dashboards : alerts;

  const toggleSelect = useCallback((id: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }, []);

  const selectAll = useCallback(() => {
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
  }, [items, selected]);

  const selectedCount = items.filter((i) => selected.has(i.id)).length;

  const handleStartMigration = useCallback(() => {
    const toMigrate = items
      .filter((i) => selected.has(i.id))
      .map((i) => ({
        id: i.id,
        name: i.name,
        type: activeTab === "dashboards" ? "Dashboard" : "Check Rule",
      }));

    setPreviewId(null);
    migration.startMigration(direction, toMigrate);
  }, [items, selected, activeTab, direction, migration]);

  const handleReset = useCallback(() => {
    migration.reset();
    setSelected(new Set());
  }, [migration]);

  const handleTabChange = useCallback((tab: ResourceTab) => {
    setActiveTab(tab);
    setPreviewId(null);
  }, []);

  return (
    <div className="h-screen flex flex-col overflow-hidden bg-[#0C0E14] text-[#E8ECF4]" style={{ fontFamily: "var(--font-ibm-plex), 'IBM Plex Sans', sans-serif" }}>
      <HeaderBar
        kibanaStatus={connections.kibana}
        dash0Status={connections.dash0}
        direction={direction}
        onDirectionChange={setDirection}
        migrationState={migration.status}
      />

      <div className="flex flex-1 overflow-hidden">
        <ResourceNav
          activeTab={activeTab}
          onTabChange={handleTabChange}
          dashboards={dashboards}
          alerts={alerts}
          selected={selected}
          onToggleSelect={toggleSelect}
          onSelectAll={selectAll}
          onPreview={(id) => setPreviewId(id || null)}
          previewId={previewId}
          migrationState={migration.status}
          migrationItems={migration.items}
          selectedCount={selectedCount}
          onStartMigration={handleStartMigration}
          onResetMigration={handleReset}
          direction={direction}
        />

        <main className="flex-1 overflow-auto bg-[#0C0E14]">
          {migration.status === "idle" && !previewId && (
            <EmptyState
              dashCount={dashboards.length}
              alertCount={alerts.length}
              direction={direction}
            />
          )}
          {migration.status === "idle" && previewId && (
            <PreviewPane preview={MOCK_PREVIEW} direction={direction} />
          )}
          {(migration.status === "running" || migration.status === "complete") && (
            <MigrationTracker
              items={migration.items}
              isComplete={migration.status === "complete"}
              completedCount={migration.completedCount}
              warningCount={migration.warningCount}
              failedCount={migration.failedCount}
            />
          )}
        </main>
      </div>

      <StatusBar
        kibanaStatus={connections.kibana}
        dash0Status={connections.dash0}
        migrationState={migration.status}
        direction={direction}
      />
    </div>
  );
}
