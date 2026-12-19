"use client";

import type { Monitor, MonitorInput } from "@/entities/monitor/model/monitor";
import { MonitorForm } from "@/entities/monitor/ui/monitor-form";
import { api } from "@/shared/api/api";

export function EditMonitorForm({ monitor, pending, onPendingChange, onUpdated }: { monitor: Monitor; pending: boolean; onPendingChange: (pending: boolean) => void; onUpdated: (monitor: Monitor) => void }) {
  const submit = async (value: MonitorInput) => {
    onPendingChange(true);
    try {
      const response = await api.put<{ monitor: Monitor }>(`monitors/${monitor.id}`, value);
      onUpdated(response.data.monitor);
    } finally { onPendingChange(false); }
  };
  return <MonitorForm key={monitor.id} monitor={monitor} pending={pending} onSubmit={submit} />;
}
