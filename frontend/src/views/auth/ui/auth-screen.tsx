"use client";

import { useEffect, useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/providers/auth/auth-provider";

type Auth = ReturnType<typeof useAuth>;

export default function AuthScreen() {
  const auth: Auth = useAuth();
  const router = useRouter();
  const { user, loading, error, register, login, clearError } = auth;
  const [mode, setMode] = useState<"login" | "register">("login");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    if (!loading && user) router.replace("/");
  }, [loading, router, user]);

  if (loading && !user) return <main className="auth-shell"><p>Проверяем сессию…</p></main>;
  if (user) return <main className="auth-shell"><p>Открываем мониторинг…</p></main>;

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    clearError();
    setFormError(null);
    if (mode === "register" && (username.trim().length < 3 || username.trim().length > 32)) return setFormError("Имя пользователя должно содержать от 3 до 32 символов.");
    if (!/^\S+@\S+\.\S+$/.test(email)) return setFormError("Введите корректный email.");
    if (mode === "register" && password.length < 8) return setFormError("Пароль должен содержать минимум 8 символов.");
    await (mode === "register" ? register(username, email, password) : login(email, password));
  };

  return (
    <main className="auth-shell">
      <section className="card">
        <p className="eyebrow">Uptime App</p>
        <h1>{mode === "login" ? "Войдите в аккаунт" : "Создайте аккаунт"}</h1>
        <p className="muted">Мониторинг сервисов начинается с безопасной сессии.</p>
        <div className="tabs">
          <button type="button" className={mode === "login" ? "tab active" : "tab"} onClick={() => { setMode("login"); clearError(); }}>Войти</button>
          <button type="button" className={mode === "register" ? "tab active" : "tab"} onClick={() => { setMode("register"); clearError(); }}>Регистрация</button>
        </div>
        <form onSubmit={submit}>
          {mode === "register" && <label>Имя пользователя<input value={username} onChange={(event) => setUsername(event.target.value)} autoComplete="username" required /></label>}
          <label>Email<input type="email" value={email} onChange={(event) => setEmail(event.target.value)} autoComplete="email" required /></label>
          <label>Пароль<input type="password" value={password} onChange={(event) => setPassword(event.target.value)} autoComplete={mode === "login" ? "current-password" : "new-password"} required /></label>
          {(formError || error) && <p className="error">{formError || error}</p>}
          <button className="button" type="submit" disabled={loading}>{loading ? "Подождите…" : mode === "login" ? "Войти" : "Создать аккаунт"}</button>
        </form>
      </section>
    </main>
  );
}
