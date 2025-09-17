// src/pages/Login.tsx
import { useState } from "react";
import { login, saveAuthToStorage } from "../lib/api";
import { useNavigate } from "react-router-dom";

export default function Login() {
  const nav = useNavigate();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPass, setShowPass] = useState(false);
  const [loading, setLoading] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setErr(null);

    const u = username.trim();
    const p = password.trim();
    if (!u || !p) {
      setErr("Informe usuário e senha.");
      return;
    }

    setLoading(true);
    try {
      const auth = await login(u, p);
      saveAuthToStorage(auth);
      nav("/chat", { replace: true });
    } catch (e: any) {
      setErr(e?.message ?? "Falha ao autenticar");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div style={styles.wrap}>
      <form onSubmit={onSubmit} style={styles.card} autoComplete="on">
        <h1 style={{ margin: 0 }}>Financial Chat</h1>
        <p style={{ marginTop: 8, opacity: 0.8 }}>Access your account</p>

        <label style={styles.label}>
          Usuário
          <input
            type="text"
            value={username}
            onChange={(e) => setUsername(e.currentTarget.value)}
            placeholder="seu usuário"
            style={styles.input}
            autoFocus
          />
        </label>

        <label style={styles.label}>
          Senha
          <div style={{ position: "relative" }}>
            <input
              type={showPass ? "text" : "password"}
              value={password}
              onChange={(e) => setPassword(e.currentTarget.value)}
              placeholder="••••••••"
              style={styles.input}
            />
            <button
              type="button"
              onClick={() => setShowPass((v) => !v)}
              style={styles.peekBtn}
              aria-label={showPass ? "Hide password" : "Show password"}
            >
              {showPass ? "🙈" : "👁️"}
            </button>
          </div>
        </label>

        {err && (
          <div style={styles.error} role="alert">
            {err}
          </div>
        )}

        <button type="submit" disabled={loading} style={styles.primaryBtn}>
          {loading ? "Entrando..." : "Entrar"}
        </button>

        <button
          type="button"
          onClick={() => nav("/signup")}
          style={{ ...styles.primaryBtn, background: "#4ade80", marginTop: 4 }}
        >
          Create Account
        </button>

      </form>
    </div>
  );
}

const styles: Record<string, React.CSSProperties> = {
  wrap: {
    minHeight: "100vh",
    display: "grid",
    placeItems: "center",
    background:
      "linear-gradient(135deg, rgba(2,0,36,1) 0%, rgba(18,18,38,1) 40%, rgba(28,28,60,1) 100%)",
    padding: 16,
  },
  card: {
    width: "100%",
    maxWidth: 380,
    background: "white",
    borderRadius: 16,
    padding: 24,
    boxShadow: "0 10px 30px rgba(0,0,0,.15)",
    display: "grid",
    gap: 12,
  },
  label: {
    display: "grid",
    gap: 6,
    fontSize: 14,
    fontWeight: 600,
  },
  input: {
    outline: "none",
    border: "1px solid #e3e3e3",
    borderRadius: 10,
    padding: "10px 12px",
    fontSize: 14,
    width: "100%",
  },
  peekBtn: {
    position: "absolute",
    right: 8,
    top: 6,
    border: "none",
    background: "transparent",
    cursor: "pointer",
    fontSize: 18,
  },
  primaryBtn: {
    marginTop: 6,
    padding: "10px 12px",
    fontWeight: 700,
    borderRadius: 10,
    border: "none",
    color: "white",
    background:
      "linear-gradient(135deg, rgba(99,102,241,1) 0%, rgba(59,130,246,1) 100%)",
    cursor: "pointer",
  },
  error: {
    background: "#ffe6e6",
    border: "1px solid #ffb3b3",
    color: "#a30000",
    borderRadius: 10,
    padding: "8px 10px",
    fontSize: 13,
  },
};