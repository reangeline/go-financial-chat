package entity_test

import (
	"testing"

	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

func TestUser_TableDriven(t *testing.T) {
	t.Parallel()

	tests := []struct {
		nameTest string
		username string
		passhash string
		wantErr  error
	}{
		{"ok_normaliza_email_and_verify_id", "Renato", "h123", nil},
		{"error_name_short", "R", "h", entity_user.ErrInvalidName},
		{"error_hash_blank", "Renato", "   ", entity_user.ErrInvalidPassHash},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.nameTest, func(t *testing.T) {
			t.Parallel()
			u, err := entity_user.NewUser(tc.username, tc.passhash)

			if tc.wantErr != nil {
				if err == nil || err != tc.wantErr {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if u.ID() == "" {
				t.Fatalf("expected non-empty ID")
			}
			if u.UserName() != tc.username {
				t.Fatalf("name mismatch: %q vs %q", u.UserName(), tc.username)
			}
			if u.PassHash() != tc.passhash {
				t.Fatalf("passhash mismatch")
			}

		})
	}

}
