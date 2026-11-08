import { FormEvent, useCallback, useEffect, useState } from "react";
import { api, apiURL, getToken, setToken } from "./api";
import { emptyGuestForm, Guest, GuestForm } from "./types";

type AuthMode = "login" | "register";

export default function App() {
  const [authMode, setAuthMode] = useState<AuthMode>("login");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [token, setTokenState] = useState<string | null>(getToken());
  const [userID, setUserID] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const [guests, setGuests] = useState<Guest[]>([]);
  const [query, setQuery] = useState("");
  const [form, setForm] = useState<GuestForm>(emptyGuestForm());
  const [editingID, setEditingID] = useState<number | null>(null);

  const loadGuests = useCallback(async (q: string) => {
    const qs = q.trim() ? `?q=${encodeURIComponent(q.trim())}` : "";
    const items = await api<Guest[]>(`/guests${qs}`, { auth: true });
    setGuests(items);
  }, []);

  useEffect(() => {
    if (!token) {
      setUserID(null);
      setGuests([]);
      return;
    }
    api<{ user_id: number }>("/me", { auth: true })
      .then(async (data) => {
        setUserID(data.user_id);
        await loadGuests("");
      })
      .catch(() => {
        setToken(null);
        setTokenState(null);
        setUserID(null);
      });
  }, [token, loadGuests]);

  async function onAuthSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setBusy(true);
    try {
      if (authMode === "register") {
        await api("/auth/register", {
          method: "POST",
          body: JSON.stringify({ email, password }),
        });
      }
      const data = await api<{ token: string }>("/auth/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });
      setToken(data.token);
      setTokenState(data.token);
    } catch (err) {
      setError(err instanceof Error ? err.message : "request failed");
    } finally {
      setBusy(false);
    }
  }

  function logout() {
    setToken(null);
    setTokenState(null);
    setUserID(null);
    setGuests([]);
    setEditingID(null);
    setForm(emptyGuestForm());
  }

  async function onSearch(e: FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      await loadGuests(query);
    } catch (err) {
      setError(err instanceof Error ? err.message : "search failed");
    }
  }

  function startEdit(g: Guest) {
    setEditingID(g.id);
    setForm({
      full_name: g.full_name,
      phone: g.phone,
      room_number: g.room_number,
      check_in: g.check_in,
      check_out: g.check_out,
      note: g.note,
    });
  }

  function resetForm() {
    setEditingID(null);
    setForm(emptyGuestForm());
  }

  async function onGuestSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setBusy(true);
    try {
      if (editingID == null) {
        await api<Guest>("/guests", {
          method: "POST",
          auth: true,
          body: JSON.stringify(form),
        });
      } else {
        await api<Guest>(`/guests/${editingID}`, {
          method: "PUT",
          auth: true,
          body: JSON.stringify(form),
        });
      }
      resetForm();
      await loadGuests(query);
    } catch (err) {
      setError(err instanceof Error ? err.message : "save failed");
    } finally {
      setBusy(false);
    }
  }

  async function onDelete(id: number) {
    if (!confirm("Удалить запись?")) return;
    setError(null);
    try {
      await api(`/guests/${id}`, { method: "DELETE", auth: true });
      if (editingID === id) resetForm();
      await loadGuests(query);
    } catch (err) {
      setError(err instanceof Error ? err.message : "delete failed");
    }
  }

  return (
    <main className="page wide">
      <header className="header">
        <div>
          <h1>Записная книжка отеля</h1>
          <p className="muted">API: {apiURL}</p>
        </div>
        {token && (
          <div className="header-actions">
            <span className="muted">user_id: {userID ?? "…"}</span>
            <button type="button" onClick={logout}>
              Выйти
            </button>
          </div>
        )}
      </header>

      {!token ? (
        <section className="panel">
          <div className="tabs">
            <button
              type="button"
              className={authMode === "login" ? "active" : ""}
              onClick={() => setAuthMode("login")}
            >
              Вход
            </button>
            <button
              type="button"
              className={authMode === "register" ? "active" : ""}
              onClick={() => setAuthMode("register")}
            >
              Регистрация
            </button>
          </div>
          <form onSubmit={onAuthSubmit} className="form">
            <label>
              Email
              <input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
                autoComplete="username"
              />
            </label>
            <label>
              Пароль (мин. 6)
              <input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                minLength={6}
                autoComplete={authMode === "login" ? "current-password" : "new-password"}
              />
            </label>
            {error && <p className="error">{error}</p>}
            <button type="submit" disabled={busy}>
              {busy ? "…" : authMode === "login" ? "Войти" : "Зарегистрироваться"}
            </button>
          </form>
        </section>
      ) : (
        <>
          {error && <p className="error banner">{error}</p>}

          <section className="panel">
            <h2>{editingID == null ? "Новая запись" : `Редактирование #${editingID}`}</h2>
            <form onSubmit={onGuestSubmit} className="form grid-2">
              <label>
                ФИО
                <input
                  value={form.full_name}
                  onChange={(e) => setForm({ ...form, full_name: e.target.value })}
                  required
                />
              </label>
              <label>
                Телефон
                <input
                  value={form.phone}
                  onChange={(e) => setForm({ ...form, phone: e.target.value })}
                  required
                />
              </label>
              <label>
                Номер комнаты
                <input
                  value={form.room_number}
                  onChange={(e) => setForm({ ...form, room_number: e.target.value })}
                  required
                />
              </label>
              <label>
                Заезд
                <input
                  type="date"
                  value={form.check_in}
                  onChange={(e) => setForm({ ...form, check_in: e.target.value })}
                  required
                />
              </label>
              <label>
                Выезд
                <input
                  type="date"
                  value={form.check_out}
                  onChange={(e) => setForm({ ...form, check_out: e.target.value })}
                  required
                />
              </label>
              <label className="full">
                Заметка
                <input
                  value={form.note}
                  onChange={(e) => setForm({ ...form, note: e.target.value })}
                />
              </label>
              <div className="actions full">
                <button type="submit" disabled={busy}>
                  {busy ? "…" : editingID == null ? "Создать" : "Сохранить"}
                </button>
                {editingID != null && (
                  <button type="button" onClick={resetForm}>
                    Отмена
                  </button>
                )}
              </div>
            </form>
          </section>

          <section className="panel">
            <div className="list-head">
              <h2>Записи</h2>
              <form onSubmit={onSearch} className="search">
                <input
                  placeholder="Поиск: ФИО, телефон, номер…"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                />
                <button type="submit">Найти</button>
              </form>
            </div>

            {guests.length === 0 ? (
              <p className="muted">Пока нет записей</p>
            ) : (
              <ul className="guest-list">
                {guests.map((g) => (
                  <li key={g.id}>
                    <div>
                      <strong>{g.full_name}</strong>
                      <div className="muted">
                        {g.phone} · комн. {g.room_number} · {g.check_in} → {g.check_out}
                      </div>
                      {g.note && <div className="note">{g.note}</div>}
                    </div>
                    <div className="row-actions">
                      <button type="button" onClick={() => startEdit(g)}>
                        Изменить
                      </button>
                      <button type="button" onClick={() => onDelete(g.id)}>
                        Удалить
                      </button>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </main>
  );
}
