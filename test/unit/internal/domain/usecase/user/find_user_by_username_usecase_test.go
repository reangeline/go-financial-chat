package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
	usecase "github.com/reangeline/go-financial-chat/internal/domain/usecase/user"
	mock "github.com/reangeline/go-financial-chat/test/unit/internal/domain/usecase/mocks"
)

func TestFindUserByUserNameUseCase_Execute(t *testing.T) {
	t.Parallel()

	baseTime := time.Unix(1_700_000_000, 0).UTC()
	sentinel := errors.New("repo out")

	type input struct {
		username string
	}

	tests := []struct {
		nameTest string
		seed     []entity_user.User
		repoErr  error
		in       input
		wantID   string // se encontrado, ID esperado
		wantErr  error  // erro esperado (se houver)
	}{
		{
			nameTest: "ok_found",
			seed:     []entity_user.User{mock.MustUser(entity_user.NewUser("U-1", "reangeline", "h", baseTime))},
			in:       input{username: "reangeline"},
			wantID:   "U-1",
		},
		{
			nameTest: "not_found",
			seed:     []entity_user.User{mock.MustUser(entity_user.NewUser("U-2", "reangeline", "h", baseTime))},
			in:       input{username: "reangeline2"},
		},
		{
			nameTest: "erro_repo_propagado",
			repoErr:  sentinel,
			in:       input{username: "reangeline"},
			wantErr:  sentinel,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.nameTest, func(t *testing.T) {
			t.Parallel()
			repo := &mock.FakeUserRepo{CreateErr: tc.repoErr}

			for _, u := range tc.seed {
				repo.Seed(u)
			}
			repo.FindErr = tc.repoErr

			uc := usecase.NewFindUserByUserNameUseCase(repo)

			got, err := uc.Execute(tc.in.username)

			if (tc.wantErr == nil && err != nil) || (tc.wantErr != nil && err != tc.wantErr) {
				t.Fatalf("erro inesperado: want=%v got=%v", tc.wantErr, err)
			}

			if tc.wantErr != nil {
				return
			}

			if tc.wantID != "" {

				if diff := cmp.Diff(tc.wantID, got.IDUser()); diff != "" {
					t.Fatalf("ID diff (-want +got):\n%s", diff)
				}

				wantEmail := tc.in.username
				if diff := cmp.Diff(wantEmail, got.UserName()); diff != "" {
					t.Fatalf("UserName diff (-want +got):\n%s", diff)
				}
			} else {
				if got.IDUser() != "" {
					t.Fatalf("esperava zero-value (não encontrado), mas veio ID=%s", got.IDUser())
				}
			}
		})
	}
}
