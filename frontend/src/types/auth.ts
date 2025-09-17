// src/types/auth.ts
export type LoginResponseWire =
  | {
      // camelCase (ex.: swagger inicial)
      access_token: string;
      access_expires_at: string;   // RFC3339
      refresh_token: string;
      refresh_expires_at: string;  // RFC3339
      session_id: string;
      user_name?: string;
    }
  | {
      // PascalCase (ex.: payload que você mostrou depois)
      AccessToken: string;
      AccessExpiresAt: string;
      RefreshToken: string;
      RefreshExpiresAt: string;
      SessionID: string;
      UserName?: string;
    };

export interface LoginResponse {
  accessToken: string;
  accessExpiresAt: string;
  refreshToken: string;
  refreshExpiresAt: string;
  sessionId: string;
  userName?: string;
}

export interface AuthState extends LoginResponse {}