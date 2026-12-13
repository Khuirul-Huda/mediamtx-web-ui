package store

import (
	"context"
	"errors"
	"testing"
)

func newTestChannel(name, path string) Channel {
	return Channel{Name: name, Path: path, Source: "rtsp://camera.example/" + path, Description: "desc " + name}
}

func TestCreateChannelDuplicatePathReturnsConflict(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	if _, err := s.CreateChannel(ctx, newTestChannel("one", "cam")); err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}

	// Act
	_, err := s.CreateChannel(ctx, newTestChannel("two", "cam"))

	// Assert
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("CreateChannel duplicate path error = %v, want ErrConflict", err)
	}
}

func TestCreateChannelDuplicateNameReturnsConflict(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	if _, err := s.CreateChannel(ctx, newTestChannel("front", "cam1")); err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}

	// Act
	_, err := s.CreateChannel(ctx, newTestChannel("front", "cam2"))

	// Assert
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("CreateChannel duplicate name error = %v, want ErrConflict", err)
	}
}

func TestCreateChannelStoresFlagsAndReturnsID(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	c := newTestChannel("yard", "yard")
	c.Record = true
	c.Managed = true

	// Act
	got, err := s.CreateChannel(context.Background(), c)

	// Assert
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	if got.ID == 0 || !got.Record || !got.Managed || got.CreatedAt.IsZero() {
		t.Errorf("created channel = %+v", got)
	}
}

func TestChannelByIDMissingReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	_, err := s.ChannelByID(context.Background(), 404)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("ChannelByID error = %v, want ErrNotFound", err)
	}
}

func TestListChannelsOrdersByName(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	for _, c := range []Channel{newTestChannel("zeta", "z"), newTestChannel("alpha", "a")} {
		if _, err := s.CreateChannel(ctx, c); err != nil {
			t.Fatalf("CreateChannel: %v", err)
		}
	}

	// Act
	list, err := s.ListChannels(ctx)

	// Assert
	if err != nil {
		t.Fatalf("ListChannels: %v", err)
	}
	if len(list) != 2 || list[0].Name != "alpha" || list[1].Name != "zeta" {
		t.Errorf("ListChannels order = %+v", list)
	}
}

func TestUpdateChannelChangesFieldsAndKeepsCreatedAt(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	created, err := s.CreateChannel(ctx, newTestChannel("gate", "gate"))
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	edit := created
	edit.Name = "gate-north"
	edit.Description = "new description"
	edit.Record = true

	// Act
	updated, err := s.UpdateChannel(ctx, edit)

	// Assert
	if err != nil {
		t.Fatalf("UpdateChannel: %v", err)
	}
	if updated.Name != "gate-north" || updated.Description != "new description" || !updated.Record {
		t.Errorf("updated fields = %+v", updated)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("CreatedAt changed: %v -> %v", created.CreatedAt, updated.CreatedAt)
	}
}

func TestUpdateChannelMissingReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	c := newTestChannel("ghost", "ghost")
	c.ID = 404

	// Act
	_, err := s.UpdateChannel(context.Background(), c)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("UpdateChannel error = %v, want ErrNotFound", err)
	}
}

func TestUpdateChannelToTakenPathReturnsConflict(t *testing.T) {
	// Arrange
	s := openTestStore(t)
	ctx := context.Background()
	if _, err := s.CreateChannel(ctx, newTestChannel("a", "path-a")); err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	b, err := s.CreateChannel(ctx, newTestChannel("b", "path-b"))
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	b.Path = "path-a"

	// Act
	_, err = s.UpdateChannel(ctx, b)

	// Assert
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("UpdateChannel error = %v, want ErrConflict", err)
	}
}

func TestDeleteChannelMissingReturnsNotFound(t *testing.T) {
	// Arrange
	s := openTestStore(t)

	// Act
	err := s.DeleteChannel(context.Background(), 404)

	// Assert
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("DeleteChannel error = %v, want ErrNotFound", err)
	}
}
