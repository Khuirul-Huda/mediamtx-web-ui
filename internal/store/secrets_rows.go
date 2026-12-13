package store

import (
	"context"
	"fmt"
	"strconv"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
)

// channelSource is one channel's id and stored source text.
type channelSource struct {
	id   int64
	text string
}

// settingEntry is one row of the settings table.
type settingEntry struct {
	key   string
	value []byte
}

const (
	selectChannelSourcesSQL = `SELECT id, source FROM channels`
	updateChannelSourceSQL  = `UPDATE channels SET source = ? WHERE id = ?`
	selectSettingValuesSQL  = `SELECT key, value FROM settings`
	updateSettingValueSQL   = `UPDATE settings SET value = ? WHERE key = ?`
)

// rekeyChannelSources opens each sealed channel source with old and seals it with next.
func rekeyChannelSources(ctx context.Context, r sqlRunner, old, next *secretbox.Box) error {
	rows, err := r.QueryContext(ctx, selectChannelSourcesSQL)
	if err != nil {
		return fmt.Errorf("listing channel sources: %w", err)
	}
	sources, err := collectRows(rows, scanChannelSource)
	if err != nil {
		return err
	}
	for _, src := range sources {
		plaintext, err := old.Open(src.text, channelSourceAAD(src.id))
		if err != nil {
			return fmt.Errorf("opening source of channel %d: %w", src.id, err)
		}
		if err := writeChannelSource(ctx, sealWriter{run: r, box: next}, src.id, string(plaintext)); err != nil {
			return err
		}
	}
	return nil
}

// rekeySettings opens each sealed setting with old and seals it with next. Plain settings are left alone.
func rekeySettings(ctx context.Context, r sqlRunner, old, next *secretbox.Box) error {
	rows, err := r.QueryContext(ctx, selectSettingValuesSQL)
	if err != nil {
		return fmt.Errorf("listing settings: %w", err)
	}
	values, err := collectRows(rows, scanSettingValue)
	if err != nil {
		return err
	}
	for _, v := range values {
		if !secretbox.IsSealed(string(v.value)) {
			continue
		}
		plaintext, err := old.Open(string(v.value), settingAAD(v.key))
		if err != nil {
			return fmt.Errorf("opening setting %q: %w", v.key, err)
		}
		if err := writeSealedSetting(ctx, sealWriter{run: r, box: next}, v.key, plaintext); err != nil {
			return err
		}
	}
	return nil
}

// sealWriter stores values sealed with box through run, which is a transaction or the database.
type sealWriter struct {
	run sqlRunner
	box *secretbox.Box
}

// writeChannelSource seals plaintext for channel id and stores it.
func writeChannelSource(ctx context.Context, w sealWriter, id int64, plaintext string) error {
	sealed, err := sealChannelSource(w.box, id, plaintext)
	if err != nil {
		return err
	}
	if _, err := w.run.ExecContext(ctx, updateChannelSourceSQL, sealed, id); err != nil {
		return fmt.Errorf("storing source of channel %d: %w", id, err)
	}
	return nil
}

// writeSealedSetting seals plaintext under key and stores it.
func writeSealedSetting(ctx context.Context, w sealWriter, key string, plaintext []byte) error {
	sealed, err := w.box.Seal(plaintext, settingAAD(key))
	if err != nil {
		return fmt.Errorf("sealing setting %q: %w", key, err)
	}
	if _, err := w.run.ExecContext(ctx, upsertSettingSQL, key, []byte(sealed)); err != nil {
		return fmt.Errorf("writing setting %q: %w", key, err)
	}
	return nil
}

// settingValue reads the raw stored value of key inside r, or returns ErrNotFound.
func settingValue(ctx context.Context, r sqlRunner, key string) ([]byte, error) {
	var value []byte
	if err := r.QueryRowContext(ctx, selectSettingSQL, key).Scan(&value); err != nil {
		return nil, fmt.Errorf("reading setting %q: %w", key, notFound(err))
	}
	return value, nil
}

// sealChannelSource seals plaintext for the channel with id.
func sealChannelSource(box *secretbox.Box, id int64, plaintext string) (string, error) {
	sealed, err := box.Seal([]byte(plaintext), channelSourceAAD(id))
	if err != nil {
		return "", fmt.Errorf("sealing source of channel %d: %w", id, err)
	}
	return sealed, nil
}

func channelSourceAAD(id int64) string {
	return secretbox.AAD(channelsTable, sourceColumn, strconv.FormatInt(id, 10))
}

func settingAAD(key string) string {
	return secretbox.AAD(settingsTable, valueColumn, key)
}

func scanChannelSource(row rowScanner) (channelSource, error) {
	var src channelSource
	if err := row.Scan(&src.id, &src.text); err != nil {
		return channelSource{}, err
	}
	return src, nil
}

func scanSettingValue(row rowScanner) (settingEntry, error) {
	var entry settingEntry
	if err := row.Scan(&entry.key, &entry.value); err != nil {
		return settingEntry{}, err
	}
	return entry, nil
}

// openOneSealedValue opens the first sealed channel source or setting with box. It
// returns ErrWrongKey when that value does not open, and nil when nothing is sealed.
func openOneSealedValue(ctx context.Context, r sqlRunner, box *secretbox.Box) error {
	value, aad, err := firstSealedValue(ctx, r)
	if err != nil || value == "" {
		return err
	}
	if _, err := box.Open(value, aad); err != nil {
		return ErrWrongKey
	}
	return nil
}

// firstSealedValue returns one sealed value and its AAD, or "" when nothing is sealed.
func firstSealedValue(ctx context.Context, r sqlRunner) (value, aad string, err error) {
	rows, err := r.QueryContext(ctx, selectChannelSourcesSQL)
	if err != nil {
		return "", "", fmt.Errorf("listing channel sources: %w", err)
	}
	sources, err := collectRows(rows, scanChannelSource)
	if err != nil {
		return "", "", err
	}
	for _, src := range sources {
		if secretbox.IsSealed(src.text) {
			return src.text, channelSourceAAD(src.id), nil
		}
	}
	return firstSealedSetting(ctx, r)
}

// firstSealedSetting returns one sealed setting value and its AAD, or "" when none is sealed.
func firstSealedSetting(ctx context.Context, r sqlRunner) (value, aad string, err error) {
	rows, err := r.QueryContext(ctx, selectSettingValuesSQL)
	if err != nil {
		return "", "", fmt.Errorf("listing settings: %w", err)
	}
	entries, err := collectRows(rows, scanSettingValue)
	if err != nil {
		return "", "", err
	}
	for _, e := range entries {
		if secretbox.IsSealed(string(e.value)) {
			return string(e.value), settingAAD(e.key), nil
		}
	}
	return "", "", nil
}
