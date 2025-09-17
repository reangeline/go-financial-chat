package entity_test

import (
	"testing"
	"time"

	entity "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/message"
)

func TestNewMessage_Success(t *testing.T) {
	authorID := "user-renato"
	roomID := "room-general"
	text := "Hello, world!"

	msg, err := entity.NewMessage(authorID, roomID, text)
	if err != nil {
		t.Fatalf("NewMessage() unexpected error: %v", err)
	}

	if msg.ID() == "" {
		t.Errorf("expected non-empty ID")
	}
	if msg.AuthorID() != authorID {
		t.Errorf("AuthorID mismatch: got %q want %q", msg.AuthorID(), authorID)
	}
	if msg.RoomID() != roomID {
		t.Errorf("RoomID mismatch: got %q want %q", msg.RoomID(), roomID)
	}
	if msg.Text() != text {
		t.Errorf("Text mismatch: got %q want %q", msg.Text(), text)
	}
	if msg.CreatedAt() != nil {
		t.Errorf("CreatedAt should be nil until SetCreatedAt is called")
	}
}

func TestNewMessage_InvalidAuthorID(t *testing.T) {
	cases := []string{"", "   ", "\n\t"}
	for _, author := range cases {
		_, err := entity.NewMessage(author, "room-general", "hi")
		if err == nil {
			t.Fatalf("expected error for invalid authorID %q, got nil", author)
		}
		if err != entity.ErrInvalidAuthorID {
			t.Fatalf("expected ErrInvalidAuthorID, got %v", err)
		}
	}
}

func TestNewMessage_InvalidText(t *testing.T) {
	cases := []string{"", "   ", "\n\t"}
	for _, txt := range cases {
		_, err := entity.NewMessage("user-reangeline", "room-general", txt)
		if err == nil {
			t.Fatalf("expected error for invalid text %q, got nil", txt)
		}
		if err != entity.ErrInvalidMessageText {
			t.Fatalf("expected ErrInvalidMessageText, got %v", err)
		}
	}
}

func TestNewMessage_TextPreserved(t *testing.T) {
	msg, err := entity.NewMessage("user-renato", "room-general", "   hey   ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Spec atual: valida com TrimSpace, mas **preserva** o texto original
	if msg.Text() != "   hey   " {
		t.Fatalf("expected original text preserved, got %q", msg.Text())
	}
}

func TestSetID(t *testing.T) {
	msg, err := entity.NewMessage("user-renato", "room-general", "yo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// ok
	if err := (&msg).SetID("custom-id-123"); err != nil {
		t.Fatalf("SetID unexpected error: %v", err)
	}
	if msg.ID() != "custom-id-123" {
		t.Fatalf("ID mismatch: got %q", msg.ID())
	}

	// inválido
	if err := (&msg).SetID("   "); err == nil {
		t.Fatalf("expected error for blank id, got nil")
	} else if err != entity.ErrInvalidMessageID {
		t.Fatalf("expected ErrInvalidMessageID, got %v", err)
	}
}

func TestSetCreatedAt(t *testing.T) {
	msg, err := entity.NewMessage("user-reangeline", "room-general", "time!")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	now := time.Unix(1_700_000_000, 0).UTC()
	(&msg).SetCreatedAt(now)

	got := msg.CreatedAt()
	if got == nil {
		t.Fatalf("CreatedAt should not be nil after SetCreatedAt")
	}
	if !got.UTC().Equal(now) {
		t.Fatalf("CreatedAt mismatch: got %v want %v", got, now)
	}
}

func TestNewMessage_GeneratesUniqueIDs(t *testing.T) {
	const n = 5
	ids := make(map[string]struct{}, n)

	for i := 0; i < n; i++ {
		msg, err := entity.NewMessage("user-renato", "room-general", "hello")
		if err != nil {
			t.Fatalf("NewMessage unexpected error: %v", err)
		}
		if msg.ID() == "" {
			t.Fatalf("expected non-empty ID on iteration %d", i)
		}
		if _, dup := ids[msg.ID()]; dup {
			t.Fatalf("duplicate id generated: %s", msg.ID())
		}
		ids[msg.ID()] = struct{}{}
	}
}
