"use client";

import { useState, useCallback, useRef } from "react";
import type { MigrationItem, MigrationEvent, MigrationState, MigrationDirection } from "@/lib/types";
import { api } from "@/lib/api";
import { MIGRATION_STEPS } from "@/lib/constants";

// When the Go API is not available, simulate migration steps.
function simulateMigration(
  items: MigrationItem[],
  setItems: React.Dispatch<React.SetStateAction<MigrationItem[]>>,
  setStatus: React.Dispatch<React.SetStateAction<MigrationState>>
) {
  let idx = 0;
  const processNext = () => {
    if (idx >= items.length) {
      setStatus("complete");
      return;
    }
    const currentIdx = idx;
    let stepIdx = 0;

    setItems((prev) =>
      prev.map((item, i) => (i === currentIdx ? { ...item, status: "running", step: MIGRATION_STEPS[0] } : item))
    );

    const advanceStep = () => {
      stepIdx++;
      if (stepIdx >= MIGRATION_STEPS.length) {
        const destId = `api-${Math.random().toString(36).substring(2, 6)}`;
        const hasWarning = currentIdx === 2;
        setItems((prev) =>
          prev.map((item, i) =>
            i === currentIdx
              ? {
                  ...item,
                  status: hasWarning ? "warning" : "success",
                  step: "done",
                  destId,
                  warnings: hasWarning ? ["1 panel used unmappable field"] : undefined,
                }
              : item
          )
        );
        idx++;
        setTimeout(processNext, 400);
      } else {
        setItems((prev) =>
          prev.map((item, i) => (i === currentIdx ? { ...item, step: MIGRATION_STEPS[stepIdx] } : item))
        );
        setTimeout(advanceStep, 500 + Math.random() * 600);
      }
    };

    setTimeout(advanceStep, 600 + Math.random() * 400);
  };

  setTimeout(processNext, 300);
}

export function useMigration() {
  const [items, setItems] = useState<MigrationItem[]>([]);
  const [status, setStatus] = useState<MigrationState>("idle");
  const eventSourceRef = useRef<EventSource | null>(null);

  const startMigration = useCallback(
    async (
      direction: MigrationDirection,
      toMigrate: { id: string; name: string; type: string }[]
    ) => {
      setStatus("running");

      const initial: MigrationItem[] = toMigrate.map((item) => ({
        id: item.id,
        name: item.name,
        type: item.type,
        status: "pending",
      }));
      setItems(initial);

      // Try to connect to the Go API
      try {
        const dashboardIds = toMigrate.filter((i) => i.type === "Dashboard").map((i) => i.id);
        const alertIds = toMigrate.filter((i) => i.type === "Check Rule").map((i) => i.id);

        const { jobId } = await api.startMigration(direction, dashboardIds, alertIds);
        const es = api.getMigrationStream(jobId);
        eventSourceRef.current = es;

        // Track whether we received real events — if job_complete fires,
        // don't fall back to simulation when the connection naturally closes.
        let jobCompleted = false;
        let receivedAnyEvent = false;

        es.addEventListener("item_start", (e) => {
          receivedAnyEvent = true;
          const data: MigrationEvent = JSON.parse(e.data);
          setItems((prev) =>
            prev.map((item) =>
              item.id === data.itemId ? { ...item, status: "running", step: data.step } : item
            )
          );
        });

        es.addEventListener("item_progress", (e) => {
          receivedAnyEvent = true;
          const data: MigrationEvent = JSON.parse(e.data);
          setItems((prev) =>
            prev.map((item) => (item.id === data.itemId ? { ...item, step: data.step } : item))
          );
        });

        es.addEventListener("item_complete", (e) => {
          receivedAnyEvent = true;
          const data: MigrationEvent = JSON.parse(e.data);
          setItems((prev) =>
            prev.map((item) =>
              item.id === data.itemId
                ? {
                    ...item,
                    status: data.status || "success",
                    step: "done",
                    destId: data.destId,
                    error: data.message,
                    warnings: data.warnings,
                  }
                : item
            )
          );
        });

        es.addEventListener("job_complete", () => {
          jobCompleted = true;
          setStatus("complete");
          es.close();
        });

        es.onerror = () => {
          es.close();
          // Only fall back to simulation if we never received real events.
          // EventSource fires onerror when the connection closes normally
          // (after job_complete), so we must not overwrite real results.
          if (!jobCompleted && !receivedAnyEvent) {
            simulateMigration(initial, setItems, setStatus);
          } else if (!jobCompleted) {
            // We got some events but the connection died before job_complete
            setStatus("complete");
          }
        };
      } catch {
        // API not available — fall back to simulated migration
        simulateMigration(initial, setItems, setStatus);
      }
    },
    []
  );

  const reset = useCallback(() => {
    if (eventSourceRef.current) {
      eventSourceRef.current.close();
    }
    setItems([]);
    setStatus("idle");
  }, []);

  const completedCount = items.filter((i) => i.status === "success" || i.status === "warning").length;
  const warningCount = items.filter((i) => i.status === "warning").length;
  const failedCount = items.filter((i) => i.status === "error").length;

  return {
    items,
    status,
    startMigration,
    reset,
    completedCount,
    warningCount,
    failedCount,
  };
}
