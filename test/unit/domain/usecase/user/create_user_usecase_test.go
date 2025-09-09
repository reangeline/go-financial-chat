package user_usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
	usecase "github.com/reangeline/go-financial-chat/internal/domain/usecase/user"
)

func TestCreateUserUseCase_Execute_TableDriven(t *testing.T) {
	t.Parallel()

	baseTime := time.Unix(1_700_000_000, 0).UTC()
	sentinel := errors.New("repo out")

	type input struct {
		iduser, username, email, passHash string
		at                                time.Time
	}

	tests := []struct {
		nameTest   string
		seed       []entity_user.User
		repoErr    error
		in         input
		wantErr    error
		wantCreate bool
	}{
		{
			nameTest:   "ok_create_user_and_persisted",
			in:         input{"U-1", "Renato", "  REANGELINE@Example.com  ", "hash123", baseTime},
			wantErr:    nil,
			wantCreate: true,
		},
		{
			nameTest: "duplicated_email",
			seed: []entity_user.User{
				mustUser(entity_user.NewUser("U-0", "Old", "reangeline@example.com", "h", baseTime)),
			},
			in:      input{"U-2", "Alice2", "reangeline@EXAMPLE.COM", "h456", baseTime},
			wantErr: usecase.ErrEmailAlreadyInUse,
		},
		{
			nameTest:   "error_validation_email_invalid",
			in:         input{"U-2", "Renato", "invalid-email", "h", baseTime},
			wantErr:    entity_user.ErrInvalidEmail,
			wantCreate: false,
		},
		{
			nameTest:   "error_of_repository_propagated",
			repoErr:    sentinel,
			in:         input{"U-3", "Renato", "reangeline@example.com", "h", baseTime},
			wantErr:    sentinel,
			wantCreate: false,
		},
		{
			nameTest:   "erro_created_at_zero",
			in:         input{"U-4", "Renato", "reangeline@example.com", "h", time.Time{}},
			wantErr:    entity_user.ErrCreatedAtZero,
			wantCreate: false,
		},
	}

	for _, tc := range tests {

		t.Run(tc.nameTest, func(t *testing.T) {
			t.Parallel()

			repo := &FakeUserRepo{createErr: tc.repoErr}

			for _, u := range tc.seed {
				repo.Seed(u)
			}

			repo.createErr = tc.repoErr
			uc := usecase.NewCreateUserUseCase(repo)

			u, err := uc.Execute(tc.in.iduser, tc.in.username, tc.in.email, tc.in.passHash, tc.in.at)

			if (tc.wantErr == nil && err != nil) || (tc.wantErr != nil && err != tc.wantErr) {
				t.Fatalf("unexpected error: want %v, got %v", tc.wantErr, err)
			}

			if tc.wantErr != nil {
				if tc.wantErr == usecase.ErrEmailAlreadyInUse || tc.wantErr == entity_user.ErrInvalidEmail {
					if countByEmail(repo, entity_user.NormalizeEmail(tc.in.email)) != len(tc.seed) {
						t.Fatalf("should not create on error; seed=%d created=%d",
							len(tc.seed), countByEmail(repo, entity_user.NormalizeEmail(tc.in.email)))
					}
				}
				return
			}

			if !tc.wantCreate {
				if len(repo.created) != 0 {
					t.Fatalf("repo.Save should not be call; created=%d", len(repo.created))
				}
				return
			}

			if len(repo.created) != 1 {
				t.Fatalf("expected 1 creation in the repo, got %d", len(repo.created))
			}

			if diff := cmp.Diff(tc.in.iduser, u.IDUser()); diff != "" {
				t.Fatalf("ID diff (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.in.username, u.UserName()); diff != "" {
				t.Fatalf("UserName diff (-want +got):\n%s", diff)
			}
			wantEmail := entity_user.NormalizeEmail(tc.in.email)
			if diff := cmp.Diff(wantEmail, u.Email().String()); diff != "" {
				t.Fatalf("Email diff (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.in.passHash, u.PassHash()); diff != "" {
				t.Fatalf("PassHash diff (-want +got):\n%s", diff)
			}
			if !u.CreatedAt().Equal(tc.in.at.UTC()) {
				t.Fatalf("CreatedAt mismatch: want %v got %v", tc.in.at.UTC(), u.CreatedAt())
			}

			saved := repo.created[0]
			if diff := cmp.Diff(u.IDUser(), saved.IDUser()); diff != "" {
				t.Fatalf("Saved.IDUser diff (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(u.Email().String(), saved.Email().String()); diff != "" {
				t.Fatalf("Saved.Email diff (-want +got):\n%s", diff)
			}
		})
	}
}

// Helpers

func mustUser(u entity_user.User, err error) entity_user.User {
	if err != nil {
		panic(err)
	}
	return u
}

func countByEmail(repo *FakeUserRepo, email string) int {
	repo.mu.RLock()
	defer repo.mu.RUnlock()
	norm := entity_user.NormalizeEmail(email)
	cnt := 0
	for _, u := range repo.created {
		if u.Email().String() == norm {
			cnt++
		}
	}
	return cnt
}
