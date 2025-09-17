package usecase_test

import (
	"errors"

	"testing"

	usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/user"
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
	repository "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/repository/postgres"
	mock "github.com/reangeline/go-financial-chat/backend-chat/internal/testkit/fakes"
)

func TestLoginUserUseCase_Execute(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("repo out")

	tests := []struct {
		nameTest string
		seed     []entity_user.User
		repoErr  error
		username string
		plain    string
		wantID   bool
		wantErr  error
	}{
		{
			nameTest: "ok_login",
			seed: []entity_user.User{
				mock.MustUser(entity_user.NewUser("reangeline", "HASH(s3cret123)")),
			},
			username: "reangeline",
			plain:    "s3cret123",
			wantID:   true,
		},
		{
			nameTest: "wrong_password",
			seed: []entity_user.User{
				mock.MustUser(entity_user.NewUser("reangeline", "HASH(correct)")),
			},
			username: "reangeline",
			plain:    "wrong",
			wantErr:  usecase.ErrInvalidCredentials,
		},
		{
			nameTest: "user_not_found",
			username: "reangeline",
			plain:    "any",
			wantErr:  repository.ErrUserNotFound,
		},
		{
			nameTest: "repo_error",
			repoErr:  sentinel,
			username: "reangeline",
			plain:    "x",
			wantErr:  sentinel,
		},
	}

	for i := range tests {
		tc := tests[i]
		t.Run(tc.nameTest, func(t *testing.T) {
			t.Parallel()

			repo := &mock.FakeUserRepo{FindErr: tc.repoErr}
			for _, u := range tc.seed {
				repo.Seed(u)
			}

			hasher := &mock.FakeUserHasher{}
			uc := usecase.NewLoginUserUseCase(repo, hasher)

			got, err := uc.Execute(tc.username, tc.plain)

			// Verifica erro primeiro
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error mismatch: want %T %v, got %T %v", tc.wantErr, tc.wantErr, err, err)
			}

			if tc.wantErr != nil {
				// Em erro, não há efeitos colaterais (Login não persiste nada)
				return
			}

			// Sucesso

			if tc.wantID == true && got.ID() == "" {
				t.Fatal("esperava ID preenchido, veio vazio")
			}

			// if diff := cmp.Diff(tc.wantID, got.ID()); diff != "" {
			// 	t.Fatalf("ID diff (-want +got):\n%s", diff)
			// }

			// Sanidade: Compare deve aceitar a senha em plain com o hash salvo
			if err := hasher.Compare(tc.plain, got.PassHash()); err != nil {
				t.Fatalf("Compare falhou com hash salvo: %v", err)
			}
		})
	}
}
