// src/api_auth_storage.ts

export type Session = {
  userId: string
  userName: string
  accessToken: string
  refreshToken: string
  accessExpiresAt: string
  refreshExpiresAt: string
  sessionId: string
}

const KEY = "auth"

export function saveSession(sess: Session) {
  localStorage.setItem(KEY, JSON.stringify(sess))
}

export function getSession(): Session | null {
  const raw = localStorage.getItem(KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as Session
  } catch {
    return null
  }
}

export function clearSession() {
  localStorage.removeItem(KEY)
}

export function isSessionValid(): boolean {
  const sess = getSession()
  if (!sess) return false
  const exp = new Date(sess.accessExpiresAt).getTime()
  return Date.now() < exp
}