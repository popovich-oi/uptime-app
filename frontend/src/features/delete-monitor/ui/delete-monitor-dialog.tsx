"use client";

import { useEffect, useRef } from "react";
import type { Monitor } from "@/entities/monitor/model/monitor";

export function DeleteMonitorDialog({ monitor, pending, error, onCancel, onConfirm }: { monitor: Monitor; pending: boolean; error: string | null; onCancel: () => void; onConfirm: () => void }) {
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
