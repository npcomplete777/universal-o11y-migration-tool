"use client";

import { useState } from "react";
import { PANEL_TYPE_COLORS, LENS_TYPE_LABELS } from "@/lib/constants";
import type { MigrationDirection } from "@/lib/types";

interface SourcePanel {
  idx: number;
  type: string;
  subType?: string | null;
  label: string;
  metric: string;
  groupBy?: string | null;
  filter?: string | null;
}

interface DestPanel {
  idx: number;
  type: string;
  label: string;
  query: string;
}

interface Warning {
  panelIdx?: number;
  field?: string;
  message: string;
}

interface PreviewData {
  source: {
    title: string;
    panelCount: number;
    dataViews: number;
    panels: SourcePanel[];
    warnings: Warning[];
  };
  destination: {
    title: string;
    panelCount: number;
    layouts: number;
    panels: DestPanel[];
  };
}

interface Props {
  preview: PreviewData;
  direction: MigrationDirection;
}

export function PreviewPane({ preview, direction }: Props) {
  const [showJson, setShowJson] = useState(false);

  const sourceLabel = direction === "dash0-to-kibana" ? "Dash0" : "Kibana";
  const destLabel = direction === "dash0-to-kibana" ? "Kibana" : "Dash0";

  return (
    <div className="p-6 max-w-[1200px]" style={{ animation: "slideIn 0.2s ease" }}>
      <div className="text-[11px] font-mono text-[#7A82A0] uppercase tracking-widest mb-4 font-semibold">
        Conversion Preview
      </div>

      <div className="grid grid-cols-2 gap-5">
        {/* Source */}
        <div className="bg-[#141720] rounded-xl border border-[#2A2F40] border-l-[3px] border-l-[#F04E98] overflow-hidden">
          <div className="px-[18px] py-3.5 border-b border-[#1C2030] flex items-center justify-between">
            <div>
              <div className="text-[10px] text-[#F04E98] font-mono font-semibold uppercase tracking-widest mb-1">
                Source · {sourceLabel}
              </div>
              <div className="text-base font-semibold">{preview.source.title}</div>
            </div>
            <div className="text-[11px] text-[#7A82A0] font-mono">
              {preview.source.panelCount} panels · {preview.source.dataViews} data views
            </div>
          </div>

          <div className="p-3 flex flex-col gap-2">
            {preview.source.panels.map((panel) => (
              <div key={panel.idx} className="bg-[#0C0E14] rounded-md p-2.5 px-3.5 border border-[#1C2030]">
                <div className="flex items-center justify-between mb-1.5">
                  <span className="text-[13px] font-medium">{panel.label}</span>
                  <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-[#F04E9815] text-[#F04E98]">
                    {LENS_TYPE_LABELS[panel.type] || panel.type}
                  </span>
                </div>
                <div className="text-[11px] text-[#7A82A0] font-mono flex gap-3">
                  <span>metric: {panel.metric}</span>
                  {panel.groupBy && <span>group: {panel.groupBy}</span>}
                  {panel.filter && <span className="text-[#FFB020]">filter: {panel.filter}</span>}
                </div>
              </div>
            ))}
          </div>

          {preview.source.warnings.length > 0 && (
            <div className="px-3.5 py-2.5 border-t border-[#1C2030] bg-[#FFB02008]">
              {preview.source.warnings.map((w, i) => (
                <div key={i} className="flex items-start gap-2 text-xs text-[#FFB020]">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="#FFB020" strokeWidth="2" className="shrink-0 mt-0.5">
                    <path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z" />
                    <line x1="12" y1="9" x2="12" y2="13" />
                    <line x1="12" y1="17" x2="12.01" y2="17" />
                  </svg>
                  <span>
                    {w.panelIdx !== undefined ? `Panel ${w.panelIdx + 1}: ` : ""}
                    {w.message}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Destination */}
        <div className="bg-[#141720] rounded-xl border border-[#2A2F40] border-l-[3px] border-l-[#00D4AA] overflow-hidden">
          <div className="px-[18px] py-3.5 border-b border-[#1C2030] flex items-center justify-between">
            <div>
              <div className="text-[10px] text-[#00D4AA] font-mono font-semibold uppercase tracking-widest mb-1">
                Destination · {destLabel}
              </div>
              <div className="text-base font-semibold">{preview.destination.title}</div>
            </div>
            <div className="text-[11px] text-[#7A82A0] font-mono">
              {preview.destination.panelCount} panels · {preview.destination.layouts} layout
            </div>
          </div>

          <div className="p-3 flex flex-col gap-2">
            {preview.destination.panels.map((panel) => (
              <div key={panel.idx} className="bg-[#0C0E14] rounded-md p-2.5 px-3.5 border border-[#1C2030]">
                <div className="flex items-center justify-between mb-1.5">
                  <span className="text-[13px] font-medium">{panel.label}</span>
                  <span
                    className="text-[10px] font-mono px-2 py-0.5 rounded"
                    style={{
                      background: `${PANEL_TYPE_COLORS[panel.type] || "#90A4AE"}20`,
                      color: PANEL_TYPE_COLORS[panel.type] || "#90A4AE",
                    }}
                  >
                    {panel.type}
                  </span>
                </div>
                <div className="text-[11px] text-[#00D4AA] font-mono bg-[#00D4AA08] px-2.5 py-1.5 rounded overflow-x-auto whitespace-nowrap">
                  {panel.query}
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Actions */}
      <div className="flex items-center gap-3 mt-4">
        <button
          onClick={() => setShowJson(!showJson)}
          className="bg-transparent border border-[#2A2F40] rounded-md px-3.5 py-2 text-[#7A82A0] text-xs font-mono cursor-pointer hover:bg-[#141720] transition-colors"
        >
          {showJson ? "Hide" : "View"} Raw JSON {showJson ? "▴" : "▾"}
        </button>
        <button className="bg-transparent border border-[#2A2F40] rounded-md px-3.5 py-2 text-[#7A82A0] text-xs font-mono cursor-pointer hover:bg-[#141720] transition-colors">
          Copy CRD
        </button>
      </div>

      {showJson && (
        <div
          className="mt-3 bg-[#141720] rounded-lg border border-[#2A2F40] p-4 font-mono text-[11px] text-[#7A82A0] max-h-[300px] overflow-y-auto whitespace-pre-wrap leading-relaxed"
          style={{ animation: "slideIn 0.15s ease" }}
        >
          {JSON.stringify(
            {
              kind: "PersesDashboard",
              metadata: { name: preview.destination.title.toLowerCase().replace(/\s+/g, "-") },
              spec: {
                display: { name: preview.destination.title },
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
