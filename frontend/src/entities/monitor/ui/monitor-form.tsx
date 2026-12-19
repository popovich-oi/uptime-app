"use client";

import { FormEvent, useState } from "react";
import type { Monitor, MonitorInput } from "@/entities/monitor/model/monitor";

type IntervalUnit = MonitorInput["interval_unit"];
const multipliers: Record<IntervalUnit, number> = { seconds: 1, minutes: 60, hours: 3600 };

export function MonitorForm({ monitor, pending, onSubmit }: { monitor?: Monitor; pending: boolean; onSubmit: (value: MonitorInput) => Promise<void> }) {
  const initialUnit: IntervalUnit = monitor && monitor.interval_seconds % 3600 === 0 ? "hours" : monitor && monitor.interval_seconds % 60 === 0 ? "minutes" : "seconds";
  const [url, setURL] = useState(monitor?.url ?? "");
  const [intervalUnit, setIntervalUnit] = useState<IntervalUnit>(initialUnit);
  const [intervalValue, setIntervalValue] = useState(monitor ? monitor.interval_seconds / multipliers[initialUnit] : 5);
  const [error, setError] = useState<string | null>(null);

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!Number.isSafeInteger(intervalValue) || intervalValue < 1 || intervalValue > Math.floor(Number.MAX_SAFE_INTEGER / multipliers[intervalUnit])) {
      setError("Укажите допустимый целый интервал.");
      return;
    }
    setError(null);
    try {
      await onSubmit({ url, interval_value: intervalValue, interval_unit: intervalUnit });
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Не удалось сохранить точку мониторинга");
    }
  };

  return <form className="monitor-form" onSubmit={submit}>
    <h2>{monitor ? "Редактировать сайт" : "Добавить сайт"}</h2>
    <label>URL сайта<input type="url" maxLength={2048} value={url} onChange={(event) => setURL(event.target.value)} placeholder="https://example.com" required /></label>
    <div className="interval-fields">
      <label>Число<input type="number" min={1} max={Math.floor(Number.MAX_SAFE_INTEGER / multipliers[intervalUnit])} value={intervalValue} onChange={(event) => setIntervalValue(Number(event.target.value))} required /></label>
      <label>Единица<select value={intervalUnit} onChange={(event) => setIntervalUnit(event.target.value as IntervalUnit)}><option value="seconds">Секунды</option><option value="minutes">Минуты</option><option value="hours">Часы</option></select></label>
    </div>
    {error && <p className="error" role="alert">{error}</p>}
    <button className="button" type="submit" disabled={pending}>{pending ? "Сохраняем…" : monitor ? "Сохранить" : "Создать"}</button>
  </form>;
}
