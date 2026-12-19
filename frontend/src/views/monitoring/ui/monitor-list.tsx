import type { Monitor } from "@/entities/monitor/model/monitor";
import { DeleteMonitorButton } from "@/features/delete-monitor/ui/delete-monitor-button";

type MonitorListProps = {
  monitors: Monitor[];
  loading: boolean;
  loaded: boolean;
  pending: boolean;
  onPendingChange: (pending: boolean) => void;
  onEdit: (monitor: Monitor) => void;
  onDeleted: (id: number) => void;
};

export function MonitorList({ monitors, loading, loaded, pending, onPendingChange, onEdit, onDeleted }: MonitorListProps) {
  if (loaded && monitors.length === 0 && !loading) {
    return <div className="monitor-empty"><h2>Пока нет точек мониторинга</h2><p className="muted">Добавьте сайт, чтобы он появился в этом списке.</p></div>;
  }

  return (
    <div className="monitor-list">
      {monitors.map((monitor) => (
        <article className="monitor-card" key={monitor.id}>
          <div><strong>{monitor.url}</strong><span>Проверка: {formatInterval(monitor.interval_seconds)}</span></div>
          <span className="monitor-status">{monitor.status === "up" ? "Доступен" : monitor.status === "down" ? "Недоступен" : "Ожидает проверки"}</span>
          <div className="monitor-actions">
            <button type="button" disabled={pending} onClick={() => onEdit(monitor)} aria-label={`Редактировать ${monitor.url}`}>Редактировать</button>
            <DeleteMonitorButton monitor={monitor} pending={pending} onPendingChange={onPendingChange} onDeleted={onDeleted} />
          </div>
        </article>
      ))}
    </div>
  );
}

function formatInterval(seconds: number) {
  if (seconds % 3600 === 0) return `каждые ${seconds / 3600} ч.`;
  if (seconds % 60 === 0) return `каждые ${seconds / 60} мин.`;
  return `каждые ${seconds} сек.`;
}
