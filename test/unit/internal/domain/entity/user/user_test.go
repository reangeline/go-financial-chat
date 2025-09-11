package entity_test

import (
	"testing"
	"time"

	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

func TestUser_TableDriven(t *testing.T) {
	t.Parallel()

	baseTime := time.Unix(1_700_000_000, 0)

	tests := []struct {
		nameTest  string
		idUser    string
		username  string
		passhash  string
		createdAt time.Time
		wantErr   error
	}{
		{"ok_normaliza_email", "IDUser-1", "Renato", "h123", baseTime, nil},
		{"error_id_vazio", "", "RENATO", "h", baseTime, entity_user.ErrInvalidID},
		{"error_name_short", "U-2", "R", "h", baseTime, entity_user.ErrInvalidName},
		{"error_hash_blank", "U-4", "Renato", "   ", baseTime, entity_user.ErrInvalidPassHash},
		{"error_created_zero", "U-5", "Renato", "h", time.Time{}, entity_user.ErrCreatedAtZero},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.nameTest, func(t *testing.T) {
			t.Parallel()
			u, err := entity_user.NewUser(tc.idUser, tc.username, tc.passhash, tc.createdAt)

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
			if u.PassHash() != tc.passhash {
				t.Fatalf("passhash mismatch")
			}
			if !u.CreatedAt().Equal(tc.createdAt.UTC()) {
				t.Fatalf("createdAt mismatch: %v vs %v", u.CreatedAt(), tc.createdAt.UTC())
			}

		})
	}

}
