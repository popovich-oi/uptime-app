"use client";

import Link from "next/link";
import { useAuth } from "@/providers/auth/auth-provider";
import { ProfileHeader } from "./profile-header";
import { ProfileEditor } from "./profile-editor";

export default function ProfilePage() {
  const { user, loading, error, updateProfile, logout, clearError } = useAuth();
  if (loading) return <main className="profile-page"><p>Проверяем сессию…</p></main>;
  if (!user) return <main className="profile-page"><section className="profile-card"><h1>Сессия завершена</h1><p className="muted">Войдите, чтобы открыть профиль.</p><Link className="button profile-card__link" href="/login">Перейти ко входу</Link></section></main>;

  return <main className="dashboard"><ProfileHeader user={user} logout={logout} /><ProfileEditor user={user} updateProfile={updateProfile} error={error} clearError={clearError} /></main>;
}
