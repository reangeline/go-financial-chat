// Tipos da sessão que vamos guardar
export type Session = {
    userId: string
    userName: string
    accessToken: string
    refreshToken: string
    accessExpiresAt: string
    refreshExpiresAt: string
  }
  
  // chave no localStorage
  const KEY = "chat.session"
  
  // Salvar sessão
  export function saveSession(sess: Session) {
    localStorage.setItem(KEY, JSON.stringify(sess))
  }
  
  // Recuperar sessão
  export function getSession(): Session | null {
    const raw = localStorage.getItem(KEY)
    if (!raw) return null
    try {
      return JSON.parse(raw) as Session
    } catch {
      return null
    }
  }
  
  // Apagar sessão (logout)
  export function clearSession() {
    localStorage.removeItem(KEY)
  }