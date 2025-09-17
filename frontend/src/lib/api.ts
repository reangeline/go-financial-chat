// src/lib/api.ts
import type { LoginResponse, LoginResponseWire } from "../types/auth";
import type { Message, MessageWire } from "../types/message";
import { normalizeMessage } from "../types/message";
import type { Room } from "../types/room";

const STORAGE_KEY = "auth";
const API_BASE = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

export function authHeader(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export async function listLastMessages(token: string, roomId = "general", limit = 50): Promise<Message[]> {
  const url = new URL(`${API_BASE}/messages/last`);
  url.searchParams.set("room_id", roomId);
  url.searchParams.set("limit", String(limit));

  const res = await fetch(url.toString(), { headers: { Authorization: `Bearer ${token}` } });
  if (!res.ok) throw new Error(`Erro ao listar mensagens (${res.status})`);
  const data = (await res.json()) as { messages?: MessageWire[] } | { Messages?: MessageWire[] };
  const arr = ("messages" in data ? data.messages : (data as any).Messages) ?? [];
  let now = Date.now() - arr.length;
  return arr.map((w: any) => normalizeMessage(w, ++now));
}

export async function findRoomByName(token: string, roomname = "general"): Promise<Room> {
  const url = new URL(`${API_BASE}/rooms`);
  url.searchParams.set("roomname", roomname);

  const res = await fetch(url.toString(), { headers: { Authorization: `Bearer ${token}` } });
  if (!res.ok) throw new Error(`Erro ao buscar sala (${res.status})`);

  // Aceita 2 formatos:
  // A) { id, roomname }
  // B) { room: { id, roomname } }
  const body = await res.json();
  const room: Room = body?.room ?? body;

  if (!room?.id) {
    throw new Error("Resposta inválida do /rooms: id ausente");
  }
  return room;
}

export async function sendMessage(token: string, text: string): Promise<Message> {
  const res = await fetch(`${API_BASE}/messages/send`, {
    method: "POST",
    headers: { "Content-Type": "application/json", ...authHeader(token) },
    body: JSON.stringify({ text }),
  });
  if (!res.ok) {
    let msg = `Erro ao enviar (${res.status})`;
    try { const e = await res.json(); msg = e?.error ?? msg; } catch {}
    throw new Error(msg);
  }
  const data = (await res.json()) as MessageWire;
  return normalizeMessage(data);
}

function normalizeLoginResponse(w: LoginResponseWire): LoginResponse {
  if ("access_token" in w) {
    return {
      accessToken: w.access_token,
      accessExpiresAt: w.access_expires_at,
      refreshToken: w.refresh_token,
      refreshExpiresAt: w.refresh_expires_at,
      sessionId: w.session_id,
      userName: w.user_name,
    };
  }
  return {
    accessToken: w.AccessToken,
    accessExpiresAt: w.AccessExpiresAt,
    refreshToken: w.RefreshToken,
    refreshExpiresAt: w.RefreshExpiresAt,
    sessionId: w.SessionID,
    userName: w.UserName,
  };
}

export async function login(username: string, password: string): Promise<LoginResponse> {
  const res = await fetch(`${API_BASE}/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ username, password }),
  });

  if (!res.ok) {
    let msg = "Erro ao autenticar";
    try {
      const err = await res.json();
      msg = err?.error ?? msg;
    } catch {}
    throw new Error(msg);
  }

  const data = (await res.json()) as LoginResponseWire;
  return normalizeLoginResponse(data);
}

export function saveAuthToStorage(auth: LoginResponse) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(auth));
}

export function loadAuthFromStorage(): LoginResponse | null {
  const raw = localStorage.getItem(STORAGE_KEY);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as LoginResponse;
  } catch {
    return null;
  }
}

export function clearAuth() {
  localStorage.removeItem(STORAGE_KEY);
}