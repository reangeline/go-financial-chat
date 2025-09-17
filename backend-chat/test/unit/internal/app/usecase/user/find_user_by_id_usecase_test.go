package usecase_test

import (
	"errors"
	"testing"

	usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/user"
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
	mock "github.com/reangeline/go-financial-chat/backend-chat/internal/testkit/fakes"
)

func TestFindUserByIdUseCase_Execute(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("repo out")

	type input struct {
		id string
	}

	user, _ := entity_user.NewUser("reangeline", "secret123")
	uuid := user.ID()
	tests := []struct {
		nameTest string
		seed     []entity_user.User
		repoErr  error
		in       input
		wantID   string
		wantErr  error
	}{
		{
			nameTest: "ok_found",
			seed:     []entity_user.User{user},
			in:       input{id: uuid},
			wantID:   uuid,
		},
		{
			nameTest: "not_found",
			seed:     []entity_user.User{mock.MustUser(entity_user.NewUser("renato", "pass"))},
			in:       input{id: "non-existent-id"},
			wantErr:  errors.New("user not found"),
		},
		{
			nameTest: "repo_error_propagated",
			repoErr:  sentinel,
			in:       input{id: "user-id-123"},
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

			uc := usecase.NewFindUserByIdUseCase(repo)

			got, err := uc.Execute(tc.in.id)

			if tc.wantErr == nil && err != nil {
				t.Fatalf("unexpected error: want=%v got=%v", tc.wantErr, err)
			}

			if tc.wantErr != nil {
				// check if the type/message matches expected
				if err == nil || err.Error() != tc.wantErr.Error() {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}

			if got.ID() == "" {
				t.Fatalf("expected a valid user, got empty ID")
			}

			if tc.wantID != uuid {
				t.Fatalf("ID mismatch: got %q want %q", got.ID(), tc.wantID)

			}

		})
	}
}
