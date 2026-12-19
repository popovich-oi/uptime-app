"use client";

import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import type { Monitor } from "@/entities/monitor/model/monitor";
import { api } from "@/shared/api/api";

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

function DeleteMonitorDialog({ monitor, pending, error, onCancel, onConfirm }: { monitor: Monitor; pending: boolean; error: string | null; onCancel: () => void; onConfirm: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const element = dialog.current;
    element?.showModal();
    return () => element?.close();
  }, []);

  return <dialog ref={dialog} className="delete-dialog" aria-labelledby="delete-dialog-title" aria-describedby="delete-dialog-description" onCancel={(event) => { event.preventDefault(); if (!pending) onCancel(); }}>
    <h2 id="delete-dialog-title">Удалить сайт?</h2>
    <p id="delete-dialog-description">Точка мониторинга <strong>{monitor.url}</strong> будет удалена.</p>
    {error && <p className="error" role="alert">{error}</p>}
    <div className="delete-dialog__actions">
      <button className="button delete-dialog__cancel" type="button" onClick={onCancel} disabled={pending} autoFocus>Отмена</button>
      <button className="button delete-dialog__confirm" type="button" onClick={onConfirm} disabled={pending}>{pending ? "Удаляем…" : "Удалить"}</button>
    </div>
  </dialog>;
}
