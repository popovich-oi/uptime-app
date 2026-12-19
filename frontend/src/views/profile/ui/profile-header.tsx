"use client";

import Link from "next/link";
import Image from "next/image";
import { useState } from "react";
import type { User } from "@/providers/auth/auth-provider";

export function ProfileHeader({ user, logout }: { user: User; logout: () => Promise<void> }) {
  const [open, setOpen] = useState(false);
  const [pending, setPending] = useState(false);
  const handleLogout = async () => { setPending(true); await logout(); setPending(false); };
  return <header className="dashboard__header"><Link className="brand" href="/">Uptime App</Link><div className="profile"><div className="profile__actions"><button type="button" className="profile__trigger" aria-expanded={open} aria-haspopup="menu" onClick={() => setOpen((value) => !value)}><span className="profile__avatar">{user.avatar_url ? <Image src={user.avatar_url} alt="" width={96} height={96} unoptimized /> : user.username.charAt(0).toUpperCase()}</span><span className="profile__name">{user.username}</span><span className="profile__chevron" aria-hidden="true">{open ? "⌃" : "⌄"}</span></button><button type="button" className="profile__logout profile__logout--inline" onClick={() => void handleLogout()} disabled={pending}>{pending ? "Выходим…" : "Выйти"}</button></div>{open && <div className="profile__menu" role="menu"><div className="profile__details"><strong>{user.username}</strong><span>{user.email}</span></div><Link className="profile__link" href="/profile">Профиль</Link></div>}</div></header>;
}

