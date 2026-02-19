"use client";

import { MIGRATION_STEPS } from "@/lib/constants";
import type { MigrationItem } from "@/lib/types";

interface Props {
  items: MigrationItem[];
  isComplete: boolean;
  completedCount: number;
  warningCount: number;
  failedCount: number;
}

export function MigrationTracker({ items, isComplete, completedCount, warningCount, failedCount }: Props) {
  const total = items.length;
  const progress = total > 0 ? (completedCount / total) * 100 : 0;

  return (
    <div className="p-6 max-w-[800px]" style={{ animation: "slideIn 0.2s ease" }}>
      <div className="text-[11px] font-mono text-[#7A82A0] uppercase tracking-widest mb-4 font-semibold">
        Migration Progress
      </div>

      {/* Progress Bar */}
      <div className="mb-6">
        <div className="flex justify-between items-baseline mb-2">
          <span className="text-base font-semibold">
            {isComplete ? "Migration complete" : `Migrating ${total} items...`}
          </span>
          <span className="font-mono text-[13px] text-[#7A82A0]">
            {completedCount}/{total}
          </span>
        </div>
        <div className="h-1 bg-[#1C2030] rounded-sm overflow-hidden">
          <div
            className="h-full bg-gradient-to-r from-[#00D4AA] to-[#00B894] rounded-sm transition-[width] duration-400"
            style={{
              width: `${progress}%`,
              animation: !isComplete ? "progressPulse 2s ease infinite" : "none",
            }}
          />
        </div>
      </div>

      {/* Items */}
      <div className="flex flex-col gap-2">
        {items.map((item, i) => (
          <div
            key={item.id}
            className={`bg-[#141720] rounded-lg border p-3.5 px-[18px] ${
              item.status === "error"
                ? "border-[#FF4D6A30]"
                : item.status === "warning"
                ? "border-[#FFB02030]"
                : item.status === "success"
                ? "border-[#00D4AA20]"
                : "border-[#1C2030]"
            }`}
            style={{ animation: `slideIn 0.2s ease ${i * 0.05}s both` }}
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                {/* Status Icon */}
                <div
                  className={`w-7 h-7 rounded-md flex items-center justify-center ${
                    item.status === "success"
                      ? "bg-[#00D4AA15] text-[#00D4AA]"
                      : item.status === "warning"
                      ? "bg-[#FFB02015] text-[#FFB020]"
                      : item.status === "error"
                      ? "bg-[#FF4D6A15] text-[#FF4D6A]"
                      : "bg-[#1C2030] text-[#7A82A0]"
                  }`}
                >
                  {item.status === "success" && (
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5">
                      <polyline points="20 6 9 17 4 12" />
                    </svg>
                  )}
                  {item.status === "warning" && (
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                      <path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z" />
                      <line x1="12" y1="9" x2="12" y2="13" />
                      <line x1="12" y1="17" x2="12.01" y2="17" />
                    </svg>
                  )}
                  {item.status === "error" && (
                    <span className="text-sm font-bold">✕</span>
                  )}
                  {item.status === "running" && (
                    <svg
                      width="14"
                      height="14"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="2"
                      style={{ animation: "spin 1s linear infinite" }}
                    >
                      <path d="M21 12a9 9 0 1 1-6.219-8.56" />
                    </svg>
                  )}
                  {item.status === "pending" && <span className="text-[10px]">●</span>}
                </div>

                <div>
                  <div className="text-sm font-medium">{item.name}</div>
                  <div className="text-[11px] text-[#7A82A0] font-mono mt-0.5">
                    {item.type}
                    {item.status === "running" && item.step && (
                      <span className="text-[#00D4AA] ml-2">→ {item.step}</span>
                    )}
                    {item.warnings && item.warnings.length > 0 && (
                      <span className="text-[#FFB020] ml-2">⚠ {item.warnings[0]}</span>
                    )}
                    {item.error && (
                      <span className="text-[#FF4D6A] ml-2">✕ {item.error}</span>
                    )}
                  </div>
                </div>
              </div>

              <div className="flex items-center gap-2.5">
                {item.destId && (
                  <>
                    <span className="text-[11px] text-[#7A82A0] font-mono">{item.destId}</span>
                    <a
                      href="#"
                      className="flex items-center gap-1 text-[11px] text-[#00D4AA] no-underline font-mono px-2.5 py-1 rounded bg-[#00D4AA10] hover:bg-[#00D4AA20] transition-colors"
                    >
                      Open
                      <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                        <path d="M18 13v6a2 2 0 01-2 2H5a2 2 0 01-2-2V8a2 2 0 012-2h6" />
                        <polyline points="15 3 21 3 21 9" />
                        <line x1="10" y1="14" x2="21" y2="3" />
                      </svg>
                    </a>
                  </>
                )}
              </div>
            </div>

            {/* Step Progress */}
            {item.status === "running" && (
              <div className="flex gap-1 mt-2.5 ml-10">
                {MIGRATION_STEPS.map((step, si) => {
                  const currentStepIdx = MIGRATION_STEPS.indexOf(item.step || "");
                  const isActive = si === currentStepIdx;
                  const isDone = si < currentStepIdx;
                  return (
                    <div key={step} className="flex-1 flex flex-col gap-1">
                      <div
                        className={`h-[3px] rounded-sm transition-colors duration-300 ${
                          isDone ? "bg-[#00D4AA]" : isActive ? "bg-[#00D4AA80]" : "bg-[#1C2030]"
                        }`}
                      />
                      <span
                        className={`text-[9px] font-mono uppercase ${
                          isDone ? "text-[#00D4AA]" : isActive ? "text-[#00D4AACC]" : "text-[#4A5070]"
                        }`}
                      >
                        {step}
                      </span>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        ))}
      </div>

      {/* Summary */}
      {isComplete && (
        <div
          className="mt-5 px-[18px] py-3.5 bg-[#00D4AA08] border border-[#00D4AA20] rounded-lg flex gap-5 text-[13px] font-mono"
          style={{ animation: "slideIn 0.3s ease" }}
        >
          <span className="text-[#00D4AA]">✓ {completedCount - warningCount} succeeded</span>
          {warningCount > 0 && <span className="text-[#FFB020]">⚠ {warningCount} with warnings</span>}
          {failedCount > 0 && <span className="text-[#FF4D6A]">✕ {failedCount} failed</span>}
        </div>
      )}
    </div>
  );
}
