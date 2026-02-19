export const COLORS = {
  bgPrimary: "#0C0E14",
  bgSurface: "#141720",
  bgElevated: "#1C2030",
  bgSidebar: "#0A0C12",
  border: "#2A2F40",
  textPrimary: "#E8ECF4",
  textSecondary: "#7A82A0",
  textMuted: "#4A5070",
  accentSource: "#F04E98",
  accentDest: "#00D4AA",
  warning: "#FFB020",
  error: "#FF4D6A",
  success: "#00D4AA",
} as const;

export const PANEL_TYPE_COLORS: Record<string, string> = {
  TimeSeriesChart: "#4FC3F7",
  StatChart: "#CE93D8",
  PieChart: "#FFB74D",
  TimeSeriesTable: "#81C784",
  GaugeChart: "#F06292",
};

export const LENS_TYPE_LABELS: Record<string, string> = {
  lnsXY: "XY Chart",
  lnsMetric: "Metric",
  lnsPie: "Pie/Donut",
  lnsDatatable: "Data Table",
  lnsGauge: "Gauge",
};

export const MIGRATION_STEPS = ["converting", "creating", "updating", "verifying"];
