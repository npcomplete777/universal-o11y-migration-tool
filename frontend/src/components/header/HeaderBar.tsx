"use client";

import { ConnectionPill } from "./ConnectionPill";
import type { ConnectionStatus, MigrationDirection, MigrationState } from "@/lib/types";

interface Props {
  kibanaStatus: ConnectionStatus;
  dash0Status: ConnectionStatus;
  direction: MigrationDirection;
  onDirectionChange: (d: MigrationDirection) => void;
  migrationState: MigrationState;
}

export function HeaderBar({ kibanaStatus, dash0Status, direction, onDirectionChange, migrationState }: Props) {
  const isReverse = direction === "dash0-to-kibana";

  return (
    <header className="h-14 border-b border-[#1C2030] flex items-center justify-between px-5 shrink-0 bg-gradient-to-b from-[#10131A] to-[#0C0E14]">
      {/* Logo */}
      <div className="flex items-center gap-2.5">
        <div className="w-7 h-7 rounded-md bg-gradient-to-br from-[#F04E98] to-[#00D4AA] flex items-center justify-center text-sm font-bold">
          ⬡
        </div>
        <span className="font-mono font-bold text-[15px] tracking-tight">O11y Migrator</span>
        <span className="text-[11px] text-[#7A82A0] font-mono bg-[#141720] px-2 py-0.5 rounded ml-1">v0.1</span>
      </div>

      {/* Connection flow indicator */}
      <div className="flex items-center gap-2">
        <ConnectionPill
          label={isReverse ? "Dash0" : "Kibana"}
          status={isReverse ? dash0Status : kibanaStatus}
          accent={isReverse ? "#00D4AA" : "#F04E98"}
        />

        {/* Flow arrow with animated line */}
        <div className="flex items-center text-[#2A2F40]">
          <div
            className="w-12 h-0.5 rounded-sm"
            style={{
              background:
                migrationState === "running"
                  ? "linear-gradient(90deg, #F04E98, #00D4AA, #F04E98)"
                  : "linear-gradient(90deg, #F04E98, #00D4AA)",
              backgroundSize: migrationState === "running" ? "200% 100%" : "100% 100%",
              animation: migrationState === "running" ? "flowRight 1.5s linear infinite" : "none",
            }}
          />
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
            <line x1="5" y1="12" x2="19" y2="12" />
            <polyline points="12 5 19 12 12 19" />
          </svg>
        </div>

        <ConnectionPill
          label={isReverse ? "Kibana" : "Dash0"}
          status={isReverse ? kibanaStatus : dash0Status}
          accent={isReverse ? "#F04E98" : "#00D4AA"}
        />
      </div>

      {/* Direction toggle */}
      <div className="flex items-center gap-3">
        <button
          onClick={() => onDirectionChange(isReverse ? "kibana-to-dash0" : "dash0-to-kibana")}
          className="text-[11px] font-mono text-[#7A82A0] bg-[#141720] border border-[#2A2F40] rounded px-3 py-1.5 cursor-pointer hover:bg-[#1C2030] transition-colors"
        >
          ⇄ Swap Direction
        </button>
      </div>
    </header>
  );
}
