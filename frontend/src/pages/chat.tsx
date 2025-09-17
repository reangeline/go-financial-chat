// src/pages/Chat.tsx
import { useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { listLastMessages, sendMessage, loadAuthFromStorage } from "../lib/api";
import type { Message } from "../types/message";
import { normalizeMessage } from "../types/message";



const ROOM_ID = "c6693796-4af1-46e2-acc8-3beb78530e09 ";
const WS_BASE = import.meta.env.VITE_WS_BASE_URL ?? "ws://localhost:8080";

export default function Chat() {
  const nav = useNavigate();
  const auth = loadAuthFromStorage();
  const access_token = auth?.accessToken;

  const [messages, setMessages] = useState<Message[]>([]);
  const [text, setText] = useState("");
  const [status, setStatus] = useState<"idle"|"loading"|"connected"|"error">("idle");

  const wsRef = useRef<WebSocket | null>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const idsRef = useRef<Set<string>>(new Set()); // dedupe estável

  // scroll ao fim sempre que o número de mensagens muda
  useEffect(() => {
    const el = listRef.current;
    if (!el) return;
    el.scrollTop = el.scrollHeight;
  }, [messages.length]);

  // se não logado → login
  useEffect(() => {
    if (!access_token) nav("/login", { replace: true });
  }, [access_token, nav]);

  // carga inicial via HTTP
  useEffect(() => {
    if (!access_token) return;
    let cancel = false;
    setStatus("loading");
    listLastMessages(access_token, ROOM_ID, 50)
      .then((msgs) => {
        if (cancel) return;
        // Ordena por createdAt asc (mais antigas primeiro)
        const ordered = msgs.slice().sort((a, b) => b.createdAt - a.createdAt);
        setMessages(ordered);
        
        idsRef.current = new Set(ordered.map((m) => m.id));
        setMessages(ordered);
        setStatus("idle");
      })
      .catch((e) => {
        console.error(e);
        if (!cancel) setStatus("error");
      });
    return () => { cancel = true; };
  }, [access_token]);

  // WebSocket: entrar, receber novas msgs e acrescentar
  useEffect(() => {
    if (!access_token) return;
    // evita conexões duplicadas em StrictMode
    if (wsRef.current) return;

    const url = new URL(`${WS_BASE}/ws`);
    url.searchParams.set("room_id", ROOM_ID);
    url.searchParams.set("access_token", access_token);

    // const ws = new WebSocket(url.toString(), ["chat"]);

    const ws = new WebSocket(
      `ws://localhost:8080/ws?room_id=c6693796-4af1-46e2-acc8-3beb78530e09&access_token=${encodeURIComponent(access_token)}`
    );
    
    wsRef.current = ws;

    ws.onopen = () => setStatus("connected");
    ws.onerror = (ev) => {
      console.warn("WS error:", ev);
      setStatus("error");
    };
    ws.onclose = () => {
      setStatus("error");
      wsRef.current = null;
    };
    ws.onmessage = (ev) => {
      try {
        const data = JSON.parse(ev.data);
        // normaliza; se backend não manda created_at, usa agora
        const msg = normalizeMessage(data, Date.now());
        if (!msg.id || idsRef.current.has(msg.id)) return;
        idsRef.current.add(msg.id);
        setMessages((prev) => {
          const next = [...prev, msg];
          // mantém ordenado por createdAt asc
          next.sort((a, b) => a.createdAt - b.createdAt);
          return next;
        });
      } catch {
        // pode ser ping/controle
      }
    };

    return () => {
      ws.close();
      wsRef.current = null;
    };
  }, [access_token]);

  async function onSend(e: React.FormEvent) {
    e.preventDefault();
    const t = text.trim();
    if (!t || !access_token) return;
    setText("");
    try {
      await sendMessage(access_token, t);
      // A confirmação aparecerá pelo WS (ou será pega no próximo GET de fallback se você tiver um)
    } catch (e: any) {
      alert(e?.message ?? "Falha ao enviar");
    }
  }

  return (
    <div style={styles.shell}>
      <header style={styles.header}>
        <div>Room: <b>{ROOM_ID}</b></div>
        <div style={{ fontSize: 12, opacity: 0.8 }}>
          {status === "connected" ? "🟢 conectado"
            : status === "loading" ? "⏳ carregando..."
            : status === "error" ? "🔴 erro"
            : "•"}
        </div>
      </header>

      <div ref={listRef} style={styles.list}>
        {messages.map((m) => (
          <div key={m.id} style={styles.msg}>
            <div style={styles.meta}>
              <span style={styles.author}>{m.username ?? "bot/anon"}</span>
              <span style={styles.room}>#{m.roomId}</span>
            </div>
            <div style={styles.text}>{m.text}</div>
          </div>
        ))}
        {!messages.length && <div style={{ opacity: 0.6, padding: 16 }}>Sem mensagens ainda.</div>}
      </div>

      <form onSubmit={onSend} style={styles.form}>
        <input
          style={styles.input}
          placeholder='Digite sua mensagem (ex.: /stock=AAPL)'
          value={text}
          onChange={(e) => setText(e.currentTarget.value)}
        />
        <button style={styles.sendBtn} type="submit">Enviar</button>
      </form>
    </div>
  );
}

const styles: Record<string, React.CSSProperties> = {
  shell: {
    height: "100vh",
    display: "grid",
    gridTemplateRows: "56px 1fr 64px",
    background: "#0e0f1a",
    color: "#fff",
  },
  header: {
    display: "flex",
    alignItems: "center",
    justifyContent: "space-between",
    padding: "0 16px",
    borderBottom: "1px solid rgba(255,255,255,.08)",
    background: "rgba(20,20,35,.65)",
    backdropFilter: "blur(6px)",
  },
  list: {
    overflowY: "auto",
    padding: 16,
    display: "grid",
    gap: 10,
  },
  msg: {
    background: "rgba(255,255,255,.06)",
    border: "1px solid rgba(255,255,255,.08)",
    borderRadius: 12,
    padding: 10,
  },
  meta: {
    display: "flex",
    gap: 8,
    fontSize: 12,
    opacity: 0.7,
    marginBottom: 4,
  },
  author: { fontWeight: 700 },
  room: { fontFamily: "monospace" },
  text: { whiteSpace: "pre-wrap" },
  form: {
    display: "grid",
    gridTemplateColumns: "1fr 110px",
    gap: 8,
    padding: 12,
    borderTop: "1px solid rgba(255,255,255,.08)",
    background: "rgba(20,20,35,.65)",
    backdropFilter: "blur(6px)",
  },
  input: {
    borderRadius: 10,
    border: "1px solid rgba(255,255,255,.15)",
    background: "rgba(0,0,0,.25)",
    color: "#fff",
    padding: "10px 12px",
    outline: "none",
  },
  sendBtn: {
    borderRadius: 10,
    border: "none",
    fontWeight: 700,
    cursor: "pointer",
    background:
      "linear-gradient(135deg, rgba(99,102,241,1) 0%, rgba(59,130,246,1) 100%)",
    color: "#fff",
  },
};