"use client";

import type { ConnectionStatus, MigrationState, MigrationDirection } from "@/lib/types";

interface Props {
  kibanaStatus: ConnectionStatus;
  dash0Status: ConnectionStatus;
  migrationState: MigrationState;
  direction: MigrationDirection;
}

export function StatusBar({ kibanaStatus, dash0Status, migrationState, direction }: Props) {
  return (
    <footer className="h-8 border-t border-[#1C2030] flex items-center px-4 text-[11px] text-[#7A82A0] font-mono gap-5 shrink-0 bg-[#0A0C12]">
      <span>
        <span className={kibanaStatus === "connected" ? "text-[#F04E98]" : "text-[#FF4D6A]"}>●</span> Kibana:{" "}
        {kibanaStatus}
      </span>
      <span className="text-[#2A2F40]">│</span>
      <span>
        <span className={dash0Status === "connected" ? "text-[#00D4AA]" : "text-[#FF4D6A]"}>●</span> Dash0:{" "}
        {dash0Status}
      </span>
      <span className="text-[#2A2F40]">│</span>
      <span>
        {direction === "dash0-to-kibana" ? "Dash0 → Kibana" : "Kibana → Dash0"}
      </span>
      <span className="text-[#2A2F40]">│</span>
      <span>
        {migrationState === "running"
          ? "Migration in progress..."
          : migrationState === "complete"
          ? "Migration complete"
          : "Ready"}
      </span>
    </footer>
  );
}
