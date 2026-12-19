"use client";

import { useState } from "react";
import Image from "next/image";
import Link from "next/link";
import type { User } from "@/providers/auth/auth-provider";

export function DashboardHeader({ user, logout }: { user: User; logout: () => Promise<void> }) {
  const [profileOpen, setProfileOpen] = useState(false);
  const [logoutPending, setLogoutPending] = useState(false);

  const handleLogout = async () => {
    setLogoutPending(true);
    await logout();
    setLogoutPending(false);
  };

  return (
    <header className="dashboard__header">
      <Link className="brand" href="/">Uptime App</Link>
      <div className="profile">
        <div className="profile__actions">
          <button type="button" className="profile__trigger" aria-expanded={profileOpen} aria-haspopup="menu" onClick={() => setProfileOpen((open) => !open)}>
            <span className="profile__avatar">{user.avatar_url ? <Image src={user.avatar_url} alt="" width={96} height={96} unoptimized /> : user.username.charAt(0).toUpperCase()}</span>
            <span className="profile__name">{user.username}</span>
            <span className="profile__chevron" aria-hidden="true">{profileOpen ? "⌃" : "⌄"}</span>
          </button>
          <button type="button" className="profile__logout profile__logout--inline" onClick={() => void handleLogout()} disabled={logoutPending}>{logoutPending ? "Выходим…" : "Выйти"}</button>
        </div>
        {profileOpen && <div className="profile__menu" role="menu"><div className="profile__details"><strong>{user.username}</strong><span>{user.email}</span></div><Link className="profile__link" href="/profile">Профиль</Link></div>}
      </div>
    </header>
  );
}
