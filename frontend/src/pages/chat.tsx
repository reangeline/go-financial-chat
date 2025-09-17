// src/pages/Chat.tsx
import { useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  listLastMessages,
  sendMessage,
  loadAuthFromStorage,
  findRoomByName,
} from "../lib/api";
import type { Message } from "../types/message";
import { normalizeMessage } from "../types/message";

const WS_BASE = import.meta.env.VITE_WS_BASE_URL ?? "ws://localhost:8080";

export default function Chat() {
  const nav = useNavigate();
  const auth = loadAuthFromStorage();
  const access_token = auth?.accessToken ?? null;

  const [messages, setMessages] = useState<Message[]>([]);
  const [text, setText] = useState("");
  const [status, setStatus] =
    useState<"idle" | "loading" | "connected" | "error">("idle");
  const [roomId, setRoomId] = useState<string | null>(null);
  const [roomName] = useState("general");

  const wsRef = useRef<WebSocket | null>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const idsRef = useRef<Set<string>>(new Set()); // dedupe

  // se não logado → login
  useEffect(() => {
    if (!access_token) nav("/login", { replace: true });
  }, [access_token, nav]);

  // resolve roomId (1a etapa)
  useEffect(() => {
    if (!access_token) return;
    let cancel = false;

    (async () => {
      try {
        const room = await findRoomByName(access_token, roomName);
        if (!cancel) setRoomId(room.id);
      } catch (e) {
        console.error("findRoomByName failed:", e);
        if (!cancel) setRoomId(null);
      }
    })();

    return () => {
      cancel = true;
    };
  }, [access_token, roomName]);

  // scroll ao fim quando a quantidade muda
  useEffect(() => {
    const el = listRef.current;
    if (!el) return;
    el.scrollTop = el.scrollHeight;
  }, [messages.length]);

  // carga inicial via HTTP (2a etapa — só quando roomId estiver resolvido)
  useEffect(() => {
    if (!access_token || !roomId) return;
    let cancel = false;
    setStatus("loading");

    listLastMessages(access_token, roomId, 50)
      .then((msgs) => {
        if (cancel) return;
        // queremos antigas em cima, novas embaixo: ordenar ASC por createdAt
        const ordered = msgs.slice().sort((a, b) => a.createdAt - b.createdAt);
        idsRef.current = new Set(ordered.map((m) => m.id));
        setMessages(ordered);
        setStatus("idle");
      })
      .catch((e) => {
        console.error(e);
        if (!cancel) setStatus("error");
      });

    return () => {
      cancel = true;
    };
  }, [access_token, roomId]);

  // WebSocket: entrar após roomId e token (3a etapa)
  useEffect(() => {
    if (!access_token || !roomId) return;
    if (wsRef.current) return; // evita duplicar

    const url = new URL(`${WS_BASE}/ws`);
    url.searchParams.set("room_id", roomId);
    url.searchParams.set("access_token", access_token);

    const ws = new WebSocket(url.toString());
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

        if (data?.type === "snapshot" && Array.isArray(data.messages)) {
          // snapshot inicial: normaliza todos, cria createdAt incremental
          let now = Date.now() - data.messages.length;
          const snap = data.messages.map((w: any) =>
            normalizeMessage(w, ++now)
          );
          // garantir ordem ASC (antigas em cima)
          snap.sort((a: Message, b: Message) => a.createdAt - b.createdAt);
          idsRef.current = new Set(snap.map((m: any) => m.id));
          setMessages(snap);
          return;
        }

        // mensagem única
        const msg = normalizeMessage(data, Date.now());
        if (!msg.id || idsRef.current.has(msg.id)) return;

        idsRef.current.add(msg.id);
        setMessages((prev) => {
          const next = [...prev, msg];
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
  }, [access_token, roomId]);

  async function onSend(e: React.FormEvent) {
    e.preventDefault();
    const t = text.trim();
    if (!t || !access_token) return;
    setText("");
    try {
      await sendMessage(access_token, t);
      // chegará via WS
    } catch (e: any) {
      alert(e?.message ?? "Falha ao enviar");
    }
  }

  return (
    <div style={styles.shell}>
      <header style={styles.header}>
        <div>
          Room: <b>{roomName}</b>
        </div>
        <div style={{ fontSize: 12, opacity: 0.8 }}>
          {status === "connected"
            ? "🟢 connected"
            : status === "loading"
            ? "⏳ loading..."
            : status === "error"
            ? "🔴 error"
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
        {!messages.length && (
          <div style={{ opacity: 0.6, padding: 16 }}>Sem mensagens ainda.</div>
        )}
      </div>

      <form onSubmit={onSend} style={styles.form}>
        <input
          style={styles.input}
          placeholder='Digite sua mensagem (ex.: /stock=AAPL)'
          value={text}
          onChange={(e) => setText(e.currentTarget.value)}
        />
        <button style={styles.sendBtn} type="submit">
          Enviar
        </button>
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