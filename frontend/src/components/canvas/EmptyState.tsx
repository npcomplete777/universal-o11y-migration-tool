"use client";

import type { MigrationDirection } from "@/lib/types";

interface Props {
  dashCount: number;
  alertCount: number;
  direction: MigrationDirection;
}

export function EmptyState({ dashCount, alertCount, direction }: Props) {
  const sourceLabel = direction === "dash0-to-kibana" ? "Dash0" : "Kibana";

  return (
    <div className="flex flex-col items-center justify-center h-full gap-4 p-10">
      <div className="flex items-center gap-4 opacity-40">
        <div className="w-12 h-12 rounded-xl bg-[#F04E9815] border border-[#F04E9830] flex items-center justify-center">
          <span className="text-[22px]">{direction === "dash0-to-kibana" ? "D" : "K"}</span>
        </div>
        <div className="flex items-center gap-1 text-[#2A2F40]">
          <div className="w-8 h-px bg-[#2A2F40]" />
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
            <line x1="5" y1="12" x2="19" y2="12" />
            <polyline points="12 5 19 12 12 19" />
          </svg>
        </div>
        <div className="w-12 h-12 rounded-xl bg-[#00D4AA15] border border-[#00D4AA30] flex items-center justify-center">
          <span className="text-[22px]">{direction === "dash0-to-kibana" ? "K" : "D"}</span>
        </div>
      </div>
      <div className="text-center">
        <div className="text-base font-medium text-[#7A82A0]">Select items to preview or migrate</div>
        <div className="text-[13px] text-[#4A5070] mt-1.5 font-mono">
          {dashCount} dashboards · {alertCount} alerts available from {sourceLabel}
        </div>
      </div>
    </div>
  );
}
