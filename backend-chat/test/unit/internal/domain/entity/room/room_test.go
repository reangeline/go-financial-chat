package entity_test

import (
	"testing"
	"time"

	entity "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/room"
)

func TestNewRoom_Success(t *testing.T) {
	name := "general"

	r, err := entity.NewRoom(name)
	if err != nil {
		t.Fatalf("NewRoom() unexpected error: %v", err)
	}

	if r.ID() == "" {
		t.Errorf("expected non-empty ID")
	}
	if r.Name() != name {
		t.Errorf("Name mismatch: got %q want %q", r.Name(), name)
	}
	if r.CreatedAt() != nil {
		t.Errorf("CreatedAt should be nil until SetCreatedAt is called")
	}
}

func TestNewRoom_TrimName(t *testing.T) {
	r, err := entity.NewRoom("   general   ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// NewRoom TRIMA o nome (diferente de Message.Text, que preserva)
	if r.Name() != "general" {
		t.Fatalf("expected trimmed name 'general', got %q", r.Name())
	}
}

func TestNewRoom_InvalidName(t *testing.T) {
	cases := []string{"", "   ", "\n\t"}
	for _, n := range cases {
		_, err := entity.NewRoom(n)
		if err == nil {
			t.Fatalf("expected error for invalid name %q, got nil", n)
		}
		if err != entity.ErrInvalidRoomName {
			t.Fatalf("expected ErrInvalidRoomName, got %v", err)
		}
	}
}

func TestSetID(t *testing.T) {
	r, err := entity.NewRoom("general")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// ok
	if err := (&r).SetID("custom-room-id-123"); err != nil {
		t.Fatalf("SetID unexpected error: %v", err)
	}
	if r.ID() != "custom-room-id-123" {
		t.Fatalf("ID mismatch: got %q", r.ID())
	}

	// inválido
	if err := (&r).SetID("   "); err == nil {
		t.Fatalf("expected error for blank id, got nil")
	} else if err != entity.ErrInvalidRoomID {
		t.Fatalf("expected ErrInvalidRoomID, got %v", err)
	}
}

func TestSetCreatedAt(t *testing.T) {
	r, err := entity.NewRoom("general")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	now := time.Unix(1_700_000_000, 0).UTC()
	(&r).SetCreatedAt(now)

	got := r.CreatedAt()
	if got == nil {
		t.Fatalf("CreatedAt should not be nil after SetCreatedAt")
	}
	if !got.UTC().Equal(now) {
		t.Fatalf("CreatedAt mismatch: got %v want %v", got, now)
	}
}

func TestNewRoom_GeneratesUniqueIDs(t *testing.T) {
	const n = 5
	ids := make(map[string]struct{}, n)

	for i := 0; i < n; i++ {
		r, err := entity.NewRoom("general")
		if err != nil {
			t.Fatalf("NewRoom unexpected error: %v", err)
		}
		if r.ID() == "" {
			t.Fatalf("expected non-empty ID on iteration %d", i)
		}
		if _, dup := ids[r.ID()]; dup {
			t.Fatalf("duplicate id generated: %s", r.ID())
		}
		ids[r.ID()] = struct{}{}
	}
}
