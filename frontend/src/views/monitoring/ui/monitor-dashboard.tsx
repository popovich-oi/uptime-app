"use client";

import { useEffect, useRef, useState } from "react";
import { api } from "@/shared/api/api";
import type { Monitor } from "@/entities/monitor/model/monitor";
import { AddMonitorForm } from "@/features/add-monitor/ui/add-monitor-form";
import { EditMonitorForm } from "@/features/edit-monitor/ui/edit-monitor-form";
import { MonitorList } from "./monitor-list";

export function MonitorDashboard() {
  const [monitors, setMonitors] = useState<Monitor[]>([]);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Monitor | null>(null);
  const [pending, setPending] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [loaded, setLoaded] = useState(false);
  const sequence = useRef(0);
  useEffect(() => {
    const currentSequence = sequence;
    const id = ++currentSequence.current;
    const controller = new AbortController();
    void api.get<{ monitors: Monitor[] }>("monitors", { signal: controller.signal })
      .then((response) => { if (id === sequence.current) { setMonitors(response.data.monitors ?? []); setLoaded(true); } })
      .catch((cause) => { if (id === sequence.current && !controller.signal.aborted) setError(cause instanceof Error ? cause.message : "Не удалось загрузить точки мониторинга"); })
      .finally(() => { if (id === sequence.current) setLoading(false); });
    return () => { controller.abort(); currentSequence.current++; };
  }, []);
  useEffect(() => {
    if (loading) return;
    const timer = window.setInterval(() => {
      const id = ++sequence.current;
      void api.get<{ monitors: Monitor[] }>("monitors").then((response) => {
        if (id === sequence.current) { setMonitors(response.data.monitors ?? []); setLoaded(true); }
      }).catch(() => {});
    }, 10000);
    return () => window.clearInterval(timer);
  }, [loading]);
  const closeForm = () => { setOpen(false); setEditing(null); };
  const created = (monitor: Monitor) => {
    ++sequence.current;
    setMonitors((current) => [monitor, ...current]);
    setLoaded(true); setLoading(false); closeForm();
  };
  const updated = (monitor: Monitor) => {
    ++sequence.current;
    setMonitors((current) => current.map((item) => item.id === monitor.id ? monitor : item));
    setLoaded(true); setLoading(false); closeForm();
  };
  const deleted = (id: number) => {
    ++sequence.current;
    setMonitors((current) => current.filter((item) => item.id !== id));
    setLoaded(true); setLoading(false);
    if (editing?.id === id) closeForm();
  };
  return <section className="monitor-content">
    <div className="monitor-heading">
      <div><p className="eyebrow">Мониторинг</p><h1>Ваши сайты</h1><p className="muted">Создайте точку мониторинга и задайте период опроса.</p></div>
      <button className="button monitor-add" type="button" disabled={pending} onClick={() => { if (open) closeForm(); else { setEditing(null); setOpen(true); } }}>{open ? "Закрыть" : "Добавить сайт"}</button>
    </div>
    {open && (editing ? <EditMonitorForm key={editing.id} monitor={editing} pending={pending} onPendingChange={setPending} onUpdated={updated} /> : <AddMonitorForm pending={pending} onPendingChange={setPending} onCreated={created} />)}
    {error && <p className="error" role="alert">{error}</p>}
    {loading && <p>Загружаем точки мониторинга…</p>}
    <MonitorList monitors={monitors} loading={loading} loaded={loaded} pending={pending} onPendingChange={setPending} onEdit={(monitor) => { setEditing(monitor); setOpen(true); }} onDeleted={deleted} />
  </section>;
}
