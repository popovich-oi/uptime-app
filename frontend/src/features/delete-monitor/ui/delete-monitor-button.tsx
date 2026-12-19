"use client";

import { useState } from "react";
import { createPortal } from "react-dom";
import type { Monitor } from "@/entities/monitor/model/monitor";
import { api } from "@/shared/api/api";
import { DeleteMonitorDialog } from "./delete-monitor-dialog";

export function DeleteMonitorButton({ monitor, pending, onPendingChange, onDeleted }: { monitor: Monitor; pending: boolean; onPendingChange: (pending: boolean) => void; onDeleted: (id: number) => void }) {
  const [open, setOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const remove = async () => {
    setError(null);
    onPendingChange(true);
    try {
      await api.delete(`monitors/${monitor.id}`);
      setOpen(false);
      onDeleted(monitor.id);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Не удалось удалить точку мониторинга");
    } finally { onPendingChange(false); }
  };
  return <>
    <button type="button" disabled={pending} onClick={() => { setError(null); setOpen(true); }} aria-label={`Удалить ${monitor.url}`}>Удалить</button>
    {open && createPortal(<DeleteMonitorDialog monitor={monitor} pending={pending} error={error} onCancel={() => setOpen(false)} onConfirm={() => void remove()} />, document.body)}
  </>;
}
