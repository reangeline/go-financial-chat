// src/types/message.ts
export type MessageWire =
  | { id: string; author_id?: string | null; roomId: string; text: string; created_at?: string, username: string }
  | { ID: string; AuthorID?: string | null; RoomID: string; Text: string; CreatedAt?: string, username: string };

// Modelo interno do app
export interface Message {
  id: string;
  author_id?: string | null;
  roomId: string;
  text: string;
  createdAt: number; // timestamp ms
  username: string
}


export function normalizeMessage(m: MessageWire, fallbackNow = Date.now()): Message {
  if ("id" in m) {
    return {
      id: m.id,
      author_id: m.author_id ?? null,
      roomId: m.roomId,
      text: m.text,
      username: m.username,
      createdAt: m.created_at ? Date.parse(m.created_at) : fallbackNow,
    };
  }
  return {
    id: m.ID,
    author_id: m.AuthorID ?? null,
    roomId: m.RoomID,
    text: m.Text,
    username: m.username,
    createdAt: m.CreatedAt ? Date.parse(m.CreatedAt) : fallbackNow,
  };
}