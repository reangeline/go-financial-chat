package usecase_test

import (
	"errors"

	"testing"

	usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/user"
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
	mock "github.com/reangeline/go-financial-chat/backend-chat/internal/testkit/fakes"
)

func TestFindUserByUserNameUseCase_Execute(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("repo out")

	type input struct {
		username string
	}

	tests := []struct {
		nameTest string
		seed     []entity_user.User
		repoErr  error
		in       input
		wantID   bool
		wantErr  error
	}{
		{
			nameTest: "ok_found",
			seed:     []entity_user.User{mock.MustUser(entity_user.NewUser("reangeline", "h"))},
			in:       input{username: "reangeline"},
			wantID:   true,
		},
		{
			nameTest: "not_found",
			seed:     []entity_user.User{mock.MustUser(entity_user.NewUser("reangeline", "h"))},
			in:       input{username: "reangeline2"},
			wantErr:  errors.New("user not found"),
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

			if tc.wantErr == nil && err != nil {
				t.Fatalf("erro inesperado: want=%v got=%v", tc.wantErr, err)
			}

			if tc.wantErr != nil {
				return
			}

			if tc.wantID {
				if got.ID() == "" {
					t.Fatalf("esperava não encontrar, mas encontrou: %+v", got.ID())
				}
			}

			wantUserName := tc.in.username
			if wantUserName != got.UserName() && tc.wantErr == err {
				return
			}

			// if diff := cmp.Diff(wantUserName, got.UserName()); diff != "" {
			// 	t.Fatalf("UserName diff (-want +got):\n%s", diff)
			// }

		})
	}
}
