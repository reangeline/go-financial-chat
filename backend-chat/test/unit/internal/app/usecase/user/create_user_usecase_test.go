package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/user"
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
	mock "github.com/reangeline/go-financial-chat/backend-chat/internal/testkit/fakes"
)

func TestCreateUserUseCase_Execute_TableDriven(t *testing.T) {
	t.Parallel()

	baseTime := time.Unix(1_700_000_000, 0).UTC()
	sentinel := errors.New("repo out")

	type input struct {
		username, passHash string
		at                 *time.Time
	}

	tests := []struct {
		nameTest   string
		seed       []entity_user.User
		repoErr    error
		hasher     mock.FakeUserHasher
		in         input
		wantErr    error
		wantCreate bool
	}{
		{
			nameTest:   "ok_hasher_pass_persiste",
			in:         input{"reangeline", "s3cret123", &baseTime},
			hasher:     mock.FakeUserHasher{},
			wantCreate: true,
		},
		{
			nameTest:   "erro_hasher",
			in:         input{"reangeline", "abc", &baseTime},
			hasher:     mock.FakeUserHasher{HashErr: sentinel},
			wantErr:    sentinel,
			wantCreate: false,
		},
		{
			nameTest:   "ok_create_user_and_persisted",
			in:         input{"reangeline", "hash123", &baseTime},
			wantErr:    nil,
			wantCreate: true,
		},
		{
			nameTest: "duplicated_username",
			seed: []entity_user.User{
				mock.MustUser(entity_user.NewUser("reangeline", "h")),
			},
			hasher:  mock.FakeUserHasher{},
			in:      input{"reangeline", "h456", &baseTime},
			wantErr: usecase.ErrUserNameAlreadyInUse,
		},
		{
			nameTest:   "error_of_repository_propagated",
			repoErr:    sentinel,
			hasher:     mock.FakeUserHasher{},
			in:         input{"reangeline", "h", &baseTime},
			wantErr:    sentinel,
			wantCreate: false,
		},
	}

	for i := range tests {
		tc := tests[i]

		t.Run(tc.nameTest, func(t *testing.T) {
			t.Parallel()

			repo := &mock.FakeUserRepo{CreateErr: tc.repoErr}

			for _, u := range tc.seed {
				repo.Seed(u)
			}

			repo.CreateErr = tc.repoErr
			uc := usecase.NewCreateUserUseCase(repo, &tc.hasher)

			u, err := uc.Execute(tc.in.username, tc.in.passHash)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error mismatch: want %T %v, got %T %v", tc.wantErr, tc.wantErr, err, err)
			}

			if tc.wantErr != nil {
				if tc.wantErr == usecase.ErrUserNameAlreadyInUse {
					if mock.CountByUserName(repo, tc.in.username) != len(tc.seed) {
						t.Fatalf("should not create on error; seed=%d created=%d",
							len(tc.seed), mock.CountByUserName(repo, tc.in.username))
					}
				}
				return
			}

			if u.PassHash() == tc.in.passHash {
				t.Fatalf("hash não pode ser igual ao plain password")
			}

			if err := tc.hasher.Compare(tc.in.passHash, u.PassHash()); err != nil {
				t.Fatalf("Compare falhou para o hash retornado: %v", err)
			}

			if !tc.wantCreate {
				if len(repo.Created) != 0 {
					t.Fatalf("repo.Save should not be call; created=%d", len(repo.Created))
				}
				return
			}

			if len(repo.Created) != len(tc.seed)+1 {
				t.Fatalf("expected %d creations in repo, got %d", len(tc.seed)+1, len(repo.Created))
			}

			if diff := cmp.Diff(tc.in.username, u.UserName()); diff != "" {
				t.Fatalf("UserName diff (-want +got):\n%s", diff)
			}

			if u.CreatedAt() != nil && !u.CreatedAt().Equal(tc.in.at.UTC()) {
				t.Fatalf("CreatedAt mismatch: want %v got %v", tc.in.at.UTC(), u.CreatedAt())
			}

			saved := mock.Last(repo)
			if diff := cmp.Diff(u.ID(), saved.ID()); diff != "" {
				t.Fatalf("Saved.IDUser diff (-want +got):\n%s", diff)
			}

			if diff := cmp.Diff(u.PassHash(), saved.PassHash()); diff != "" {
				t.Fatalf("saved hash diff (-want +got):\n%s", diff)
			}
		})
	}
}
