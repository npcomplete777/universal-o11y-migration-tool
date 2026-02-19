"use client";

import type { ConnectionStatus } from "@/lib/types";

interface Props {
  label: string;
  status: ConnectionStatus;
  accent: string;
}

export function ConnectionPill({ label, status, accent }: Props) {
  const dotColor = status === "connected" ? accent : status === "reconnecting" ? "#FFB020" : "#FF4D6A";

  return (
    <div className="flex items-center gap-1.5 px-3.5 py-1.5 rounded-md bg-[#141720] border border-[#2A2F40] text-[13px] font-medium cursor-pointer hover:bg-[#1C2030] transition-colors">
      <div className="w-[7px] h-[7px] rounded-full" style={{ background: dotColor }} />
      <span className="font-mono text-xs">{label}</span>
    </div>
  );
}
