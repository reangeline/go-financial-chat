package usecase_test

import (
	"errors"
	"testing"

	usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/message"
	contract_repo "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/message"
	entity_msg "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/message"
	mocks "github.com/reangeline/go-financial-chat/backend-chat/internal/testkit/fakes"
)

func mustMsg(author, room, text string) entity_msg.Message {
	m, err := entity_msg.NewMessage(author, room, text)
	if err != nil {
		panic(err)
	}
	return m
}

func TestListLastMessagesUseCase_Execute(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("repo failure")

	type input struct {
		authorID string
		roomID   string
		limit    int
	}

	tests := []struct {
		nameTest string
		in       input
		seed     []entity_msg.Message
		repoErr  error
		wantErr  error
		wantLen  int
	}{
		{
			nameTest: "unauthorized_when_authorID_empty",
			in:       input{authorID: "", roomID: "general", limit: 10},
			wantErr:  contract_repo.ErrUnauthorized,
		},
		{
			nameTest: "default_limit_applied_when_non_positive",
			in:       input{authorID: "user-renato", roomID: "general", limit: 0},
			seed:     []entity_msg.Message{mustMsg("user-renato", "general", "hello")},
			wantLen:  1,
		},
		{
			nameTest: "custom_limit_passed_through",
			in:       input{authorID: "user-reangeline", roomID: "room-1", limit: 10},
			seed: []entity_msg.Message{
				mustMsg("user-reangeline", "room-1", "a"),
				mustMsg("user-reangeline", "room-1", "b"),
			},
			wantLen: 2,
		},
		{
			nameTest: "repo_error_propagated",
			in:       input{authorID: "user-x", roomID: "room-x", limit: 5},
			repoErr:  sentinel,
			wantErr:  sentinel,
		},
		{
			nameTest: "empty_result_ok",
			in:       input{authorID: "user-y", roomID: "room-empty", limit: 3},
			seed:     []entity_msg.Message{},
			wantLen:  0,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.nameTest, func(t *testing.T) {
			t.Parallel()

			repo := &mocks.FakeMessageRepo{FindErr: tc.repoErr}
			repo.Seed(tc.seed...)

			uc := usecase.NewListLastMessagesUseCase(repo)
			got, err := uc.Execute(tc.in.authorID, tc.in.roomID, tc.in.limit)

			if tc.wantErr != nil {
				if err == nil || err.Error() != tc.wantErr.Error() {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != tc.wantLen {
				t.Fatalf("length mismatch: got=%d want=%d", len(got), tc.wantLen)
			}
		})
	}
}
