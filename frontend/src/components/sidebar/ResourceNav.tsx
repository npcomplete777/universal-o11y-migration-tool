"use client";

import { useState } from "react";
import type { ResourceTab, MigrationState, MigrationDirection } from "@/lib/types";
import type { MigrationItem } from "@/lib/types";

interface DashboardItem {
  id: string;
  name: string;
  panels?: number;
  modified?: string;
}

interface AlertItem {
  id: string;
  name: string;
  type?: string;
  interval?: string;
  enabled?: boolean;
}

interface Props {
  activeTab: ResourceTab;
  onTabChange: (tab: ResourceTab) => void;
  dashboards: DashboardItem[];
  alerts: AlertItem[];
  selected: Set<string>;
  onToggleSelect: (id: string) => void;
  onSelectAll: () => void;
  onPreview: (id: string) => void;
  previewId: string | null;
  migrationState: MigrationState;
  migrationItems: MigrationItem[];
  selectedCount: number;
  onStartMigration: () => void;
  onResetMigration: () => void;
  direction: MigrationDirection;
}

export function ResourceNav({
  activeTab,
  onTabChange,
  dashboards,
  alerts,
  selected,
  onToggleSelect,
  onSelectAll,
  onPreview,
  previewId,
  migrationState,
  migrationItems,
  selectedCount,
  onStartMigration,
  onResetMigration,
  direction,
}: Props) {
  const [search, setSearch] = useState("");
  const items = activeTab === "dashboards" ? dashboards : alerts;
  const filtered = items.filter((i) => i.name.toLowerCase().includes(search.toLowerCase()));
  const allSelected = filtered.length > 0 && filtered.every((i) => selected.has(i.id));

  const sourceLabel = direction === "dash0-to-kibana" ? "Dash0" : "Kibana";

  return (
    <aside className="w-[300px] border-r border-[#1C2030] flex flex-col shrink-0 bg-[#0A0C12]">
      {/* Resource Tabs */}
      <div className="flex gap-0.5 p-3 pb-0">
        {[
          { key: "dashboards" as const, label: "Dashboards", count: dashboards.length },
          { key: "alerts" as const, label: "Alerts", count: alerts.length },
        ].map((tab) => (
          <button
            key={tab.key}
            onClick={() => onTabChange(tab.key)}
            className={`flex-1 px-3 py-2.5 rounded-lg border text-[13px] font-medium transition-all flex items-center gap-2 ${
              activeTab === tab.key
                ? "border-[#F04E9844] bg-[#F04E9810] text-[#E8ECF4]"
                : "border-transparent text-[#7A82A0] hover:bg-[#141720]"
            }`}
          >
            {tab.key === "dashboards" ? (
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
                <rect x="3" y="3" width="7" height="7" rx="1" />
                <rect x="14" y="3" width="7" height="7" rx="1" />
                <rect x="3" y="14" width="7" height="7" rx="1" />
                <rect x="14" y="14" width="7" height="7" rx="1" />
              </svg>
            ) : (
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
                <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9" />
                <path d="M13.73 21a2 2 0 0 1-3.46 0" />
              </svg>
            )}
            {tab.label}
            <span
              className={`ml-auto px-[7px] py-px rounded-full text-[11px] font-mono font-semibold ${
                activeTab === tab.key ? "bg-[#F04E9825] text-[#F04E98]" : "bg-[#1C2030] text-[#7A82A0]"
              }`}
            >
              {tab.count}
            </span>
          </button>
        ))}
      </div>

      {/* Controls */}
      <div className="px-4 pt-3 pb-2 flex items-center justify-between">
        <span className="text-[11px] text-[#7A82A0] uppercase font-semibold tracking-wider font-mono">
          {sourceLabel} Items
        </span>
        <button
          onClick={onSelectAll}
          className="text-[11px] text-[#F04E98] font-mono font-medium px-1.5 py-0.5 rounded cursor-pointer hover:bg-[#F04E9810]"
        >
          {allSelected ? "Deselect all" : "Select all"}
        </button>
      </div>

      {/* Search */}
      <div className="px-3 pb-2">
        <input
          type="text"
          placeholder="Filter..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="w-full bg-[#141720] border border-[#2A2F40] rounded-md px-3 py-1.5 text-xs text-[#E8ECF4] font-mono placeholder-[#4A5070] outline-none focus:border-[#F04E9860] transition-colors"
        />
      </div>

      {/* Item List */}
      <div className="flex-1 overflow-y-auto px-2">
        {filtered.map((item) => {
          const isSelected = selected.has(item.id);
          const isPreviewing = previewId === item.id;
          const migrated = migrationItems.find((mi) => mi.id === item.id);
          const migratedSuccess = migrated && (migrated.status === "success" || migrated.status === "warning");

          return (
            <div
              key={item.id}
              onClick={() => migrationState === "idle" && onPreview(isPreviewing ? "" : item.id)}
              className={`flex items-center gap-2.5 px-2.5 py-2 rounded-md cursor-pointer transition-all mb-0.5 ${
                isPreviewing ? "bg-[#1C203080] border-l-2 border-l-[#F04E98]" : "border-l-2 border-l-transparent hover:bg-[#141720]"
              }`}
            >
              {/* Checkbox */}
              <div
                onClick={(e) => {
                  e.stopPropagation();
                  if (migrationState === "idle") onToggleSelect(item.id);
                }}
                className={`w-[18px] h-[18px] rounded shrink-0 flex items-center justify-center transition-all ${
                  isSelected ? "bg-[#F04E98]" : "border-[1.5px] border-[#2A2F40]"
                }`}
              >
                {isSelected && (
                  <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="3">
                    <polyline points="20 6 9 17 4 12" />
                  </svg>
                )}
              </div>

              {/* Name + Meta */}
              <div className="flex-1 min-w-0">
                <div className="text-[13px] font-medium truncate">{item.name}</div>
                <div className="text-[11px] text-[#7A82A0] font-mono mt-0.5">
                  {"panels" in item && item.panels ? `${item.panels} panels` : ""}
                  {"type" in item && item.type ? `${item.type} · ${item.interval}` : ""}
                  {"enabled" in item && item.enabled === false && (
                    <span className="text-[#FFB020] ml-1.5">disabled</span>
                  )}
                </div>
              </div>

              {/* Status indicator */}
              {migratedSuccess && (
                <div
                  className={`w-5 h-5 rounded-full flex items-center justify-center ${
                    migrated.status === "warning" ? "bg-[#FFB02020] text-[#FFB020]" : "bg-[#00D4AA20] text-[#00D4AA]"
                  }`}
                >
                  {migrated.status === "warning" ? (
                    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                      <path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z" />
                      <line x1="12" y1="9" x2="12" y2="13" />
                      <line x1="12" y1="17" x2="12.01" y2="17" />
                    </svg>
                  ) : (
                    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="3">
                      <polyline points="20 6 9 17 4 12" />
                    </svg>
                  )}
                </div>
              )}
              {migrated && migrated.status === "running" && (
                <svg
                  width="14"
                  height="14"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="#00D4AA"
                  strokeWidth="2"
                  className="animate-spin"
                  style={{ animation: "spin 1s linear infinite" }}
                >
                  <path d="M21 12a9 9 0 1 1-6.219-8.56" />
                </svg>
              )}
            </div>
          );
        })}
      </div>

      {/* Migrate Button */}
      <div className="p-3 border-t border-[#1C2030]">
        {migrationState === "idle" && (
          <button
            onClick={onStartMigration}
            disabled={selectedCount === 0}
            className={`w-full py-3 px-4 rounded-lg text-sm font-semibold flex items-center justify-center gap-2 transition-all ${
              selectedCount > 0
                ? "bg-gradient-to-br from-[#00D4AA] to-[#00B894] text-[#0C0E14] cursor-pointer shadow-[0_4px_16px_rgba(0,212,170,0.25)] hover:shadow-[0_4px_24px_rgba(0,212,170,0.35)]"
                : "bg-[#1C2030] text-[#7A82A0] cursor-not-allowed"
            }`}
          >
            <span className="text-base">▶</span>
            Migrate Selected{selectedCount > 0 ? ` (${selectedCount})` : ""}
          </button>
        )}
        {migrationState === "running" && (
          <div className="text-center py-2.5 flex items-center justify-center gap-2 text-[#00D4AA] text-sm font-medium">
            <svg
              width="16"
              height="16"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              style={{ animation: "spin 1s linear infinite" }}
            >
              <path d="M21 12a9 9 0 1 1-6.219-8.56" />
            </svg>
            Migrating...
          </div>
        )}
        {migrationState === "complete" && (
          <button
            onClick={onResetMigration}
            className="w-full py-3 px-4 rounded-lg border border-[#2A2F40] bg-transparent text-[#E8ECF4] text-sm font-medium cursor-pointer hover:bg-[#141720] transition-colors"
          >
            ← Start New Migration
          </button>
        )}
      </div>
    </aside>
  );
}
