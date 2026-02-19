export type MigrationDirection = "kibana-to-dash0" | "dash0-to-kibana";

export interface DashboardItem {
  id: string;
  title: string;
  panelCount: number;
  updatedAt?: string;
  migrated?: boolean;
}

export interface AlertItem {
  id: string;
  name: string;
  type: string;
  enabled: boolean;
  interval: string;
  migrated?: boolean;
}

export type ResourceItem = DashboardItem | AlertItem;

export interface PreviewPanel {
  idx: number;
  type: string;
  subType?: string;
  label: string;
  metric: string;
  groupBy?: string;
  filter?: string;
}

export interface PreviewDestPanel {
  idx: number;
  type: string;
  label: string;
  query: string;
}

export interface PreviewWarning {
  panelIdx?: number;
  field?: string;
  message: string;
}

export interface PreviewResult {
  source: {
    title: string;
    panelCount: number;
    dataViews: number;
    panels: PreviewPanel[];
    warnings: PreviewWarning[];
  };
  destination: {
    title: string;
    panelCount: number;
    layouts: number;
    panels: PreviewDestPanel[];
  };
}

export type ItemStatus = "pending" | "running" | "success" | "warning" | "error";

export interface MigrationItem {
  id: string;
  name: string;
  type: string;
  status: ItemStatus;
  step?: string;
  destId?: string;
  error?: string;
  warnings?: string[];
}

export interface MigrationEvent {
  eventType: "item_start" | "item_progress" | "item_complete" | "job_complete";
  itemId?: string;
  name?: string;
  type?: string;
  step?: string;
  detail?: string;
  status?: ItemStatus;
  destId?: string;
  message?: string;
  warnings?: string[];
  total?: number;
  succeeded?: number;
  warnCount?: number;
  failed?: number;
}

export type ConnectionStatus = "connected" | "disconnected" | "reconnecting";

export type MigrationState = "idle" | "running" | "complete";

export type ResourceTab = "dashboards" | "alerts";
