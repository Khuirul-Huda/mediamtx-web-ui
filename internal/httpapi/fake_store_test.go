package httpapi

import (
	"context"
	"sync"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// fakeStore implements Store in memory. Audit entries are recorded in order so
// tests can read them back; the user and audit queries are scripted per test.
type fakeStore struct {
	mu         sync.Mutex
	audits     []store.AuditEntry
	listUsers  func(ctx context.Context) ([]store.User, error)
	userByID   func(ctx context.Context, id int64) (store.User, error)
	enableUser func(ctx context.Context, id int64) error
	listAudit  func(ctx context.Context, q store.AuditQuery) ([]store.AuditEntry, error)
}

// newFakeStore returns an empty store fake.
func newFakeStore() *fakeStore { return &fakeStore{} }

// auditEntries returns a copy of every audit entry written so far.
func (f *fakeStore) auditEntries() []store.AuditEntry {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]store.AuditEntry(nil), f.audits...)
}

// ListUsers returns the scripted users.
func (f *fakeStore) ListUsers(ctx context.Context) ([]store.User, error) {
	if f.listUsers == nil {
		return nil, nil
	}
	return f.listUsers(ctx)
}

// UserByID returns the scripted user; by default no user exists.
func (f *fakeStore) UserByID(ctx context.Context, id int64) (store.User, error) {
	if f.userByID == nil {
		return store.User{}, store.ErrNotFound
	}
	return f.userByID(ctx, id)
}

// EnableUser re-enables the scripted user.
func (f *fakeStore) EnableUser(ctx context.Context, id int64) error {
	if f.enableUser == nil {
		return nil
	}
	return f.enableUser(ctx, id)
}

// AppendAudit records the entry and returns its position as the id.
func (f *fakeStore) AppendAudit(_ context.Context, e store.AuditEntry) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.audits = append(f.audits, e)
	return int64(len(f.audits)), nil
}

// ListAudit returns the scripted audit page.
func (f *fakeStore) ListAudit(ctx context.Context, q store.AuditQuery) ([]store.AuditEntry, error) {
	if f.listAudit == nil {
		return nil, nil
	}
	return f.listAudit(ctx, q)
}

// CreateChannel is unused by the auth and admin routes.
func (f *fakeStore) CreateChannel(context.Context, store.Channel) (store.Channel, error) {
	return store.Channel{}, nil
}

// ChannelByID is unused by the auth and admin routes.
func (f *fakeStore) ChannelByID(context.Context, int64) (store.Channel, error) {
	return store.Channel{}, nil
}

// ListChannels is unused by the auth and admin routes.
func (f *fakeStore) ListChannels(context.Context) ([]store.Channel, error) { return nil, nil }

// UpdateChannel is unused by the auth and admin routes.
func (f *fakeStore) UpdateChannel(context.Context, store.Channel) (store.Channel, error) {
	return store.Channel{}, nil
}

// DeleteChannel is unused by the auth and admin routes.
func (f *fakeStore) DeleteChannel(context.Context, int64) error { return nil }

// PutOverlay does nothing; the overlay tests use a real store.
func (f *fakeStore) PutOverlay(context.Context, store.OverlayEntry) error { return nil }

// OverlayEntry answers ErrNotFound; the overlay tests use a real store.
func (f *fakeStore) OverlayEntry(context.Context, string, string, string) (store.OverlayEntry, error) {
	return store.OverlayEntry{}, store.ErrNotFound
}

// OverlayEntries returns no entries; the overlay tests use a real store.
func (f *fakeStore) OverlayEntries(context.Context, string, string) ([]store.OverlayEntry, error) {
	return nil, nil
}

// DeleteOverlayEntry does nothing; the overlay tests use a real store.
func (f *fakeStore) DeleteOverlayEntry(context.Context, string, string, string) error { return nil }

// DeleteOverlayPath does nothing; the overlay tests use a real store.
func (f *fakeStore) DeleteOverlayPath(context.Context, string) error { return nil }
