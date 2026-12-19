"use client";

import type { Monitor, MonitorInput } from "@/entities/monitor/model/monitor";
import { MonitorForm } from "@/entities/monitor/ui/monitor-form";
import { api } from "@/shared/api/api";

export function AddMonitorForm({ pending, onPendingChange, onCreated }: { pending: boolean; onPendingChange: (pending: boolean) => void; onCreated: (monitor: Monitor) => void }) {
  const submit = async (value: MonitorInput) => {
    onPendingChange(true);
    try {
      const response = await api.post<{ monitor: Monitor }>("monitors", value);
      onCreated(response.data.monitor);
    } finally { onPendingChange(false); }
  };
  return <MonitorForm pending={pending} onSubmit={submit} />;
}
