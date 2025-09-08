package entity_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

func TestUser_TableDriven(t *testing.T) {
	t.Parallel()

	baseTime := time.Unix(1_700_000_000, 0)

	tests := []struct {
		nameTest  string
		idUser    string
		username  string
		email     string
		passhash  string
		createdAt time.Time
		wantErr   error
	}{
		{"ok_normaliza_email", "IDUser-1", "Renato", "  REANGELINE@Example.com  ", "h123", baseTime, nil},
		{"error_id_vazio", "", "RENATO", "reangeline@example.com", "h", baseTime, entity_user.ErrInvalidID},
		{"error_name_short", "U-2", "R", "r@b.com", "h", baseTime, entity_user.ErrInvalidName},
		{"error_email_invalid", "U-3", "Renato", "invalid", "h", baseTime, entity_user.ErrInvalidEmail},
		{"error_hash_blank", "U-4", "Renato", "reangeline@ex.com", "   ", baseTime, entity_user.ErrInvalidPassHash},
		{"error_created_zero", "U-5", "Renato", "reangeline@ex.com", "h", time.Time{}, entity_user.ErrCreatedAtZero},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.nameTest, func(t *testing.T) {
			t.Parallel()
			u, err := entity_user.NewUser(tc.idUser, tc.username, tc.email, tc.passhash, tc.createdAt)

			if tc.wantErr != nil {
				if err == nil || err != tc.wantErr {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if u.IDUser() != tc.idUser {
				t.Fatalf("id mismatch: %q vs %q", u.IDUser(), tc.idUser)
			}
			if u.UserName() != tc.username {
				t.Fatalf("name mismatch: %q vs %q", u.UserName(), tc.username)
			}
			wantEmail := entity_user.NormalizeEmail(tc.email)
			if diff := cmp.Diff(wantEmail, u.Email().String()); diff != "" {
				t.Fatalf("email diff (-want +got):\n%s", diff)
			}
			if u.PassHash() != tc.passhash {
				t.Fatalf("passhash mismatch")
			}
			if !u.CreatedAt().Equal(tc.createdAt.UTC()) {
				t.Fatalf("createdAt mismatch: %v vs %v", u.CreatedAt(), tc.createdAt.UTC())
			}

		})
	}

}

func TestUser_Behaviors(t *testing.T) {
	t.Parallel()

	baseTime := time.Unix(1_700_000_000, 0)
	u, err := entity_user.NewUser("U-9", "Renato", "reangeline@example.com", "hashA", baseTime)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("Rename_ok", func(t *testing.T) {
		t.Parallel()
		if err := u.RenameUserName(" Renato  "); err != nil {
			t.Fatalf("unexpected: %v", err)
		}
		if u.UserName() != "Renato" {
			t.Fatalf("name should be trimmed, got %q", u.UserName())
		}
	})
	t.Run("Rename_invalido", func(t *testing.T) {
		t.Parallel()
		if err := u.RenameUserName(" "); err == nil {
			t.Fatalf("expected error")
		}
	})

}

func FuzzNormalizeEmail(f *testing.F) {
	f.Add("  Foo@Bar.com ")
	f.Add("A@B.com")
	f.Fuzz(func(t *testing.T, s string) {
		once := entity_user.NormalizeEmail(s)
		twice := entity_user.NormalizeEmail(once)
		if once != twice {
			t.Fatalf("NormalizeEmail must be idempotenty: %q vs %q", once, twice)
		}
	})
}
