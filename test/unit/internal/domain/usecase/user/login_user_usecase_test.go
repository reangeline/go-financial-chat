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

func TestLoginUserUseCase_Execute(t *testing.T) {
	t.Parallel()

	baseTime := time.Unix(1_700_000_000, 0).UTC()
	sentinel := errors.New("repo out")

	tests := []struct {
		name     string
		seed     []entity_user.User
		repoErr  error
		username string
		plain    string
		wantID   string
		wantErr  error
	}{
		{
			name: "ok_login",
			seed: []entity_user.User{
				mock.MustUser(entity_user.NewUser("U-1", "reangeline", "HASH(s3cret123)", baseTime)),
			},
			username: "reangeline",
			plain:    "s3cret123",
			wantID:   "U-1",
		},
		{
			name: "wrong_password",
			seed: []entity_user.User{
				mock.MustUser(entity_user.NewUser("U-2", "reangeline", "HASH(correct)", baseTime)),
			},
			username: "reangeline",
			plain:    "wrong",
			wantErr:  usecase.ErrInvalidCredentials,
		},
		{
			name:     "user_not_found",
			username: "reangeline",
			plain:    "any",
			wantErr:  usecase.ErrInvalidCredentials,
		},
		{
			name:     "repo_error",
			repoErr:  sentinel,
			username: "reangeline",
			plain:    "x",
			wantErr:  sentinel,
		},
	}

	for i := range tests {
		tc := tests[i]
		t.Run(tc.name, func(t *testing.T) {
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
			if diff := cmp.Diff(tc.wantID, got.IDUser()); diff != "" {
				t.Fatalf("IDUser diff (-want +got):\n%s", diff)
			}

			// Sanidade: Compare deve aceitar a senha em plain com o hash salvo
			if err := hasher.Compare(tc.plain, got.PassHash()); err != nil {
				t.Fatalf("Compare falhou com hash salvo: %v", err)
			}
		})
	}
}
