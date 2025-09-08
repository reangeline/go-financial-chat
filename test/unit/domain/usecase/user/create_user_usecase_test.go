package user_usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	contract_repository_interface "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/user"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
	usecase "github.com/reangeline/go-financial-chat/internal/domain/usecase/user"
)

type fakeUserRepo struct {
	created   []entity_user.User
	createErr error
}

var _ contract_repository_interface.UserRepositoryInterface = (*fakeUserRepo)(nil)

func (r *fakeUserRepo) Save(u entity_user.User) error {
	if r.createErr != nil {
		return r.createErr
	}

	r.created = append(r.created, u)
	return nil
}

func (r *fakeUserRepo) FindByEmail(email string) (entity_user.User, error) {
	for _, u := range r.created {
		if u.Email().String() == email {
			return u, nil
		}

	}
	return entity_user.User{}, nil
}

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

			repo := &fakeUserRepo{createErr: tc.repoErr}
			uc := usecase.NewCreateUserUseCase(repo)

			u, err := uc.Execute(tc.in.iduser, tc.in.username, tc.in.email, tc.in.passHash, tc.in.at)

			if (tc.wantErr == nil && err != nil) || (tc.wantErr != nil && err != tc.wantErr) {
				t.Fatalf("unexpected error: want %v, got %v", tc.wantErr, err)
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
