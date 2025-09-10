package auth_usecase_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	auth_contract "github.com/reangeline/go-financial-chat/internal/domain/contract/auth"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
	auth_usecase "github.com/reangeline/go-financial-chat/internal/domain/usecase/auth"
	mocks "github.com/reangeline/go-financial-chat/test/unit/internal/domain/usecase/mocks"
)

func TestAuthenticateUserUseCase_Execute(t *testing.T) {
	t.Parallel()

	baseTime := time.Unix(1_700_000_000, 0).UTC()

	tests := []struct {
		name    string
		seed    []entity_user.User
		email   string
		plain   string
		wantErr error
	}{
		{
			name: "ok_auth_emits_tokens_and_creates_session",
			seed: []entity_user.User{
				mocks.MustUser(entity_user.NewUser("U-1", "Alice", "alice@example.com", "HASH(p@ss)", baseTime)),
			},
			email: "  ALICE@EXAMPLE.COM  ",
			plain: "p@ss",
		},
		{
			name:    "invalid_email",
			email:   "invalid",
			plain:   "x",
			wantErr: entity_user.ErrInvalidEmail,
		},
		{
			name:    "user_not_found",
			email:   "ghost@example.com",
			plain:   "x",
			wantErr: auth_usecase.ErrInvalidCredentials,
		},
		{
			name: "wrong_password",
			seed: []entity_user.User{
				mocks.MustUser(entity_user.NewUser("U-2", "Bob", "bob@example.com", "HASH(correct)", baseTime)),
			},
			email:   "bob@example.com",
			plain:   "wrong",
			wantErr: auth_usecase.ErrInvalidCredentials,
		},
	}

	for i := range tests {
		tc := tests[i]
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			repo := &mocks.FakeUserRepo{}
			repo.Seed(tc.seed...)
			hasher := &mocks.FakeUserHasher{}
			tokens := &mocks.FakeTokenManager{Now: func() time.Time { return baseTime }}
			sessions := mocks.NewFakeSessionStore()

			uc := auth_usecase.NewAuthenticateUserUseCase(repo, hasher, tokens, sessions)
			uc.AccessTTL = 15 * time.Minute
			uc.RefreshTTL = 24 * time.Hour

			res, err := uc.Execute(tc.email, tc.plain, "UA", "127.0.0.1", baseTime)

			if (tc.wantErr == nil && err != nil) || (tc.wantErr != nil && !errors.Is(err, tc.wantErr)) {
				t.Fatalf("error mismatch: want=%v got=%v", tc.wantErr, err)
			}
			if tc.wantErr != nil {
				return
			}

			if res.User.IDUser() == "" || res.SessionID == "" {
				t.Fatalf("expected user and session id")
			}
			if !strings.HasPrefix(res.AccessToken, "access:"+res.User.IDUser()+":"+res.SessionID) {
				t.Fatalf("unexpected access token: %s", res.AccessToken)
			}
			if !strings.HasPrefix(res.RefreshToken, "refresh:"+res.User.IDUser()+":"+res.SessionID) {
				t.Fatalf("unexpected refresh token: %s", res.RefreshToken)
			}

			sess, err := sessions.Get(res.SessionID)
			if err != nil || sess.ID == "" {
				t.Fatalf("session not stored or error: %v", err)
			}
			if want := mocks.Sha256hex(res.RefreshToken); sess.RefreshHash != want {
				t.Fatalf("refresh hash mismatch: want=%s got=%s", want, sess.RefreshHash)
			}

			if diff := cmp.Diff("alice@example.com", res.User.Email().String()); strings.Contains(tc.name, "ok_") && diff != "" {
				t.Fatalf("email normalization diff:\n%s", diff)
			}
		})
	}
}

func TestRefreshTokenUseCase_Execute(t *testing.T) {
	t.Parallel()

	baseTime := time.Unix(1_700_000_000, 0).UTC()
	uid := "U-9"
	sid := "S-1"

	t.Run("ok_rotates_refresh_and_updates_session", func(t *testing.T) {
		t.Parallel()

		baseTime := time.Unix(1_700_000_000, 0).UTC()
		uid := "U-9"
		sid := "S-1"

		current := baseTime
		tokens := &mocks.FakeTokenManager{Now: func() time.Time { return current }}
		sessions := mocks.NewFakeSessionStore()

		refreshRaw, refreshExp, err := tokens.IssueRefreshToken(uid, sid, 24*time.Hour, nil)
		if err != nil {
			t.Fatal(err)
		}

		_ = sessions.Create(auth_contract.SessionInterface{
			ID:          sid,
			IDUser:      uid,
			RefreshHash: mocks.Sha256hex(refreshRaw),
			ExpiresAt:   refreshExp,
			CreatedAt:   baseTime,
			LastUsedAt:  baseTime,
		})

		uc := auth_usecase.NewRefreshTokenUseCase(tokens, sessions)
		uc.AccessTTL = 10 * time.Minute
		uc.RefreshTTL = 24 * time.Hour

		current = current.Add(1 * time.Second)

		res, err := uc.Execute(refreshRaw, baseTime)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}

		sess, _ := sessions.Get(sid)
		if sess.RefreshHash == mocks.Sha256hex(refreshRaw) {
			t.Fatalf("expected rotated refresh hash")
		}

		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}

		if res.IDUser != uid || res.SessionID != sid {
			t.Fatalf("ids mismatch: user=%s sid=%s", res.IDUser, res.SessionID)
		}
		if !strings.HasPrefix(res.AccessToken, "access:"+uid+":"+sid) {
			t.Fatalf("bad access token: %s", res.AccessToken)
		}
		if !strings.HasPrefix(res.RefreshToken, "refresh:"+uid+":"+sid) {
			t.Fatalf("bad refresh token: %s", res.RefreshToken)
		}

		if sess.RefreshHash == mocks.Sha256hex(refreshRaw) {
			t.Fatalf("expected rotated refresh hash")
		}
		if sess.LastUsedAt.Before(baseTime) {
			t.Fatalf("expected LastUsedAt updated")
		}
	})

	t.Run("invalid_token_string", func(t *testing.T) {
		t.Parallel()

		tokens := &mocks.FakeTokenManager{Now: func() time.Time { return baseTime }}
		sessions := mocks.NewFakeSessionStore()

		uc := auth_usecase.NewRefreshTokenUseCase(tokens, sessions)
		_, err := uc.Execute("bad", baseTime)
		if !errors.Is(err, auth_usecase.ErrInvalidRefresh) {
			t.Fatalf("want ErrInvalidRefresh, got %v", err)
		}
	})

	t.Run("session_not_found", func(t *testing.T) {
		t.Parallel()

		tokens := &mocks.FakeTokenManager{Now: func() time.Time { return baseTime }}
		sessions := mocks.NewFakeSessionStore()

		refreshRaw, _, _ := tokens.IssueRefreshToken(uid, "S-404", 24*time.Hour, nil)

		uc := auth_usecase.NewRefreshTokenUseCase(tokens, sessions)
		_, err := uc.Execute(refreshRaw, baseTime)
		if !errors.Is(err, auth_usecase.ErrInvalidRefresh) {
			t.Fatalf("want ErrInvalidRefresh, got %v", err)
		}
	})

	t.Run("hash_mismatch", func(t *testing.T) {
		t.Parallel()

		tokens := &mocks.FakeTokenManager{Now: func() time.Time { return baseTime }}
		sessions := mocks.NewFakeSessionStore()

		refreshRaw, refreshExp, _ := tokens.IssueRefreshToken(uid, sid, 24*time.Hour, nil)
		_ = sessions.Create(auth_contract.SessionInterface{
			ID:          sid,
			IDUser:      uid,
			RefreshHash: mocks.Sha256hex("other"),
			ExpiresAt:   refreshExp,
			CreatedAt:   baseTime,
			LastUsedAt:  baseTime,
		})

		uc := auth_usecase.NewRefreshTokenUseCase(tokens, sessions)
		_, err := uc.Execute(refreshRaw, baseTime)
		if !errors.Is(err, auth_usecase.ErrInvalidRefresh) {
			t.Fatalf("want ErrInvalidRefresh, got %v", err)
		}
	})

	t.Run("expired_session", func(t *testing.T) {
		t.Parallel()

		tokens := &mocks.FakeTokenManager{Now: func() time.Time { return baseTime }}
		sessions := mocks.NewFakeSessionStore()

		refreshRaw, _, _ := tokens.IssueRefreshToken(uid, sid, 24*time.Hour, nil)
		_ = sessions.Create(auth_contract.SessionInterface{
			ID:          sid,
			IDUser:      uid,
			RefreshHash: mocks.Sha256hex(refreshRaw),
			ExpiresAt:   baseTime.Add(-time.Minute),
			CreatedAt:   baseTime,
			LastUsedAt:  baseTime,
		})

		uc := auth_usecase.NewRefreshTokenUseCase(tokens, sessions)
		_, err := uc.Execute(refreshRaw, baseTime)
		if !errors.Is(err, auth_usecase.ErrInvalidRefresh) {
			t.Fatalf("want ErrInvalidRefresh, got %v", err)
		}
	})
}

func TestLogoutUseCase_Execute(t *testing.T) {
	t.Parallel()

	sessions := mocks.NewFakeSessionStore()
	_ = sessions.Create(auth_contract.SessionInterface{
		ID:        "S-9",
		IDUser:    "U-9",
		ExpiresAt: time.Now().Add(time.Hour),
	})

	uc := auth_usecase.NewLogoutUseCase(sessions)

	t.Run("ok_revokes_session", func(t *testing.T) {
		t.Parallel()

		if err := uc.Execute("S-9"); err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if got, _ := sessions.Get("S-9"); got.ID != "" {
			t.Fatalf("session should be revoked")
		}
	})

	t.Run("store_error_propagates", func(t *testing.T) {
		t.Parallel()

		s := mocks.NewFakeSessionStore()
		_ = s.Create(auth_contract.SessionInterface{ID: "S-7", IDUser: "U-7", ExpiresAt: time.Now().Add(time.Hour)})
		s.RevokeErr = errors.New("rev boom")

		uc2 := auth_usecase.NewLogoutUseCase(s)
		if err := uc2.Execute("S-7"); err == nil || err.Error() != "rev boom" {
			t.Fatalf("expected revoke error, got %v", err)
		}
	})
}
