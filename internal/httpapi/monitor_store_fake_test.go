package httpapi

import (
	"context"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// The monitoring store methods of fakeStore answer nothing: monitoring tests use a real store.

// ChannelByPath answers ErrNotFound.
func (f *fakeStore) ChannelByPath(context.Context, string) (store.Channel, error) {
	return store.Channel{}, store.ErrNotFound
}

// SetChannelMonitored does nothing.
func (f *fakeStore) SetChannelMonitored(context.Context, int64, bool) error { return nil }

// AppendMonitorEvent answers no id.
func (f *fakeStore) AppendMonitorEvent(context.Context, store.MonitorEvent) (int64, error) {
	return 0, nil
}

// ListMonitorEvents answers no events.
func (f *fakeStore) ListMonitorEvents(context.Context, store.MonitorQuery) ([]store.MonitorEvent, error) {
	return nil, nil
}

// SecretSetting answers ErrNotFound.
func (f *fakeStore) SecretSetting(context.Context, string) ([]byte, error) {
	return nil, store.ErrNotFound
}

// PutSecretSetting does nothing.
func (f *fakeStore) PutSecretSetting(context.Context, string, []byte) error { return nil }

// Setting answers ErrNotFound.
func (f *fakeStore) Setting(context.Context, string) ([]byte, error) { return nil, store.ErrNotFound }

// PutSetting does nothing.
func (f *fakeStore) PutSetting(context.Context, string, []byte) error { return nil }
