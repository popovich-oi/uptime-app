export type Monitor = { id: number; url: string; interval_seconds: number; created_at: string; status: string; last_checked_at: string | null };
export type MonitorInput = { url: string; interval_value: number; interval_unit: "seconds" | "minutes" | "hours" };
