package usecase_test

import (
	"errors"
	"testing"

	usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/message"
	entity_message "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/message"
	mock "github.com/reangeline/go-financial-chat/backend-chat/internal/testkit/fakes"
)

func TestCreateBotMessageUseCase_Execute(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("repo failure")

	type input struct {
		roomID    string
		botUserID string
		text      string
	}

	tests := []struct {
		nameTest string
		in       input
		repoErr  error
		wantErr  error
	}{
		{
			nameTest: "ok_created",
			in: input{
				roomID:    "room-general",
				botUserID: "bot-1",
				text:      "Hello from bot!",
			},
		},
		{
			nameTest: "invalid_text",
			in: input{
				roomID:    "room-general",
				botUserID: "bot-1",
				text:      "   ", // invalid
			},
			wantErr: entity_message.ErrInvalidMessageText,
		},
		{
			nameTest: "repo_error_propagated",
			in: input{
				roomID:    "room-general",
				botUserID: "bot-1",
				text:      "valid",
			},
			repoErr: sentinel,
			wantErr: sentinel,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.nameTest, func(t *testing.T) {
			t.Parallel()

			// Fake repos
			msgRepo := &mock.FakeMessageRepo{SaveErr: tc.repoErr}
			roomRepo := &mock.FakeRoomRepo{}

			uc := usecase.NewCreateBotMessageUseCase(msgRepo, roomRepo)

			got, err := uc.Execute(tc.in.roomID, tc.in.botUserID, tc.in.text)

			if tc.wantErr == nil && err != nil {
				t.Fatalf("unexpected error: want=nil got=%v", err)
			}
			if tc.wantErr != nil {
				if err == nil || err.Error() != tc.wantErr.Error() {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}

			// success path
			if got.ID() == "" {
				t.Fatalf("expected non-empty ID for created message")
			}
			if got.AuthorID() != tc.in.botUserID {
				t.Fatalf("author mismatch: got=%q want=%q", got.AuthorID(), tc.in.botUserID)
			}
			if got.RoomID() != tc.in.roomID {
				t.Fatalf("room mismatch: got=%q want=%q", got.RoomID(), tc.in.roomID)
			}
			if got.Text() != tc.in.text {
				t.Fatalf("text mismatch: got=%q want=%q", got.Text(), tc.in.text)
			}
		})
	}
}
