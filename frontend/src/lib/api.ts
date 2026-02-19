import type { DashboardItem, AlertItem, PreviewResult, MigrationDirection } from "./types";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8081";

async function fetchJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`);
  if (!res.ok) throw new Error(`API error: ${res.status} ${res.statusText}`);
  return res.json();
}

async function postJSON<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) throw new Error(`API error: ${res.status} ${res.statusText}`);
  return res.json();
}

export const api = {
  health: () => fetchJSON<{ status: string }>("/api/health"),

  listSourceDashboards: () => fetchJSON<DashboardItem[]>("/api/source/dashboards"),
  listSourceAlerts: () => fetchJSON<AlertItem[]>("/api/source/alerts"),

  previewDashboard: (id: string) => fetchJSON<PreviewResult>(`/api/source/dashboards/${id}/preview`),
  previewAlert: (id: string) => fetchJSON<PreviewResult>(`/api/source/alerts/${id}/preview`),

  listDestDashboards: () => fetchJSON<DashboardItem[]>("/api/destination/dashboards"),
  listDestAlerts: () => fetchJSON<AlertItem[]>("/api/destination/alerts"),

  startMigration: (direction: MigrationDirection, dashboardIds: string[], alertIds: string[]) =>
    postJSON<{ jobId: string }>("/api/migrate", { direction, dashboardIds, alertIds }),

  getMigrationStream: (jobId: string) => new EventSource(`${API_BASE}/api/migrate/${jobId}/stream`),
};
