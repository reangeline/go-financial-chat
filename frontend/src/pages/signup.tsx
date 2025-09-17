import React, { useState } from "react"
import { useNavigate, Link } from "react-router-dom"

export default function Signup() {
  const [username, setUsername] = useState("")
  const [password, setPassword] = useState("")
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [success, setSuccess] = useState<string | null>(null)
  const navigate = useNavigate()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError(null)
    setSuccess(null)

    const u = username.trim()
    const p = password.trim()
    if (!u || !p) {
      setError("Informe username e password.")
      return
    }

    setLoading(true)
    try {
      const res = await fetch("http://localhost:8080/users/save", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ username: u, password: p }),
      })

      if (res.status === 201) {
        // alguns handlers retornam { id, userName } ou { idUser, userName }
        // como não precisamos desses campos aqui, só confirmamos e redirecionamos
        setSuccess("Usuário criado com sucesso! Redirecionando para login...")
        setTimeout(() => navigate("/login"), 1000)
        return
      }

      // tenta ler erro do backend
      let msg = "Falha ao criar usuário."
      try {
        const data = await res.json()
        if (data?.error) msg = data.error
      } catch {}
      setError(`${msg} (HTTP ${res.status})`)
    } catch (err: any) {
      setError(err?.message ?? "Erro inesperado.")
    } finally {
      setLoading(false)
    }
  }

  return (
    <div
      style={{
        minHeight: "100vh",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        background: "#f6f7fb",
        padding: 16,
      }}
    >
      <form
        onSubmit={handleSubmit}
        style={{
          width: 360,
          background: "#fff",
          border: "1px solid #e5e7eb",
          borderRadius: 12,
          padding: 24,
          boxShadow: "0 6px 20px rgba(0,0,0,.05)",
        }}
      >
        <h2 style={{ margin: 0, marginBottom: 16 }}>Criar conta</h2>

        <label style={{ display: "block", fontSize: 14, marginBottom: 6 }}>
          Username
        </label>
        <input
          value={username}
          onChange={(e) => setUsername(e.target.value)}
          placeholder="seu-usuario"
          autoComplete="username"
          style={{
            width: "100%",
            padding: "10px 12px",
            border: "1px solid #d1d5db",
            borderRadius: 8,
            marginBottom: 12,
          }}
        />

        <label style={{ display: "block", fontSize: 14, marginBottom: 6 }}>
          Password
        </label>
        <input
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          placeholder="••••••••"
          type="password"
          autoComplete="new-password"
          style={{
            width: "100%",
            padding: "10px 12px",
            border: "1px solid #d1d5db",
            borderRadius: 8,
            marginBottom: 16,
          }}
        />

        {error && (
          <div
            style={{
              background: "#fee2e2",
              color: "#991b1b",
              padding: "8px 12px",
              borderRadius: 8,
              marginBottom: 12,
              fontSize: 14,
            }}
          >
            {error}
          </div>
        )}
        {success && (
          <div
            style={{
              background: "#dcfce7",
              color: "#166534",
              padding: "8px 12px",
              borderRadius: 8,
              marginBottom: 12,
              fontSize: 14,
            }}
          >
            {success}
          </div>
        )}

        <button
          type="submit"
          disabled={loading}
          style={{
            width: "100%",
            padding: "10px 14px",
            background: loading ? "#6b7280" : "#2563eb",
            color: "#fff",
            border: "none",
            borderRadius: 8,
            cursor: loading ? "not-allowed" : "pointer",
            fontWeight: 600,
            marginTop: 4,
          }}
        >
          {loading ? "Criando..." : "Criar conta"}
        </button>

        <div style={{ marginTop: 12, fontSize: 14, textAlign: "center" }}>
          Já tem conta? <Link to="/login">Entrar</Link>
        </div>
      </form>
    </div>
  )
}