package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// RotateStreamToken gives the user a new MediaMTX stream token and returns it once; the old one stops working.
func (s *Service) RotateStreamToken(ctx context.Context, userID int64) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}
	if err := s.store.ReplaceStreamToken(ctx, userID, hashToken(token)); err != nil {
		return "", fmt.Errorf("replacing stream token: %w", err)
	}
	return token, nil
}

// StreamTokenUser returns the enabled user that owns a stream token. It returns ErrBadToken otherwise.
func (s *Service) StreamTokenUser(ctx context.Context, token string) (store.User, error) {
	user, err := s.store.StreamTokenUser(ctx, hashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		return store.User{}, ErrBadToken
	}
	if err != nil {
		return store.User{}, fmt.Errorf("loading stream token user: %w", err)
	}
	return user, nil
}
