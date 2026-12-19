"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { useAuth } from "@/providers/auth/auth-provider";
import { DashboardHeader } from "./dashboard-header";
import { MonitorDashboard } from "./monitor-dashboard";

export default function MonitoringView() {
  const { user, loading, logout } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!loading && !user) router.replace("/login");
  }, [loading, router, user]);

  if (loading) return <main className="auth-shell"><p>Проверяем сессию…</p></main>;
  if (!user) return <main className="auth-shell"><p>Перенаправляем на страницу входа…</p><Link className="button" href="/login">Войти</Link></main>;

  return <main className="dashboard"><DashboardHeader user={user} logout={logout} /><MonitorDashboard /></main>;
}
