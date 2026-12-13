package mtx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// GlobalConfig returns the global configuration as raw JSON.
func (c *Client) GlobalConfig(ctx context.Context) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := c.get(ctx, c.api("/v3/config/global/get"), &raw); err != nil {
		return nil, fmt.Errorf("getting global config: %w", err)
	}
	return raw, nil
}

// PatchGlobalConfig applies a partial update to the global configuration.
func (c *Client) PatchGlobalConfig(ctx context.Context, patch json.RawMessage) error {
	if err := c.writeJSON(ctx, http.MethodPatch, c.api("/v3/config/global/patch"), patch); err != nil {
		return fmt.Errorf("patching global config: %w", err)
	}
	return nil
}

// PathDefaults returns the default path configuration as raw JSON.
func (c *Client) PathDefaults(ctx context.Context) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := c.get(ctx, c.api("/v3/config/path-defaults/get"), &raw); err != nil {
		return nil, fmt.Errorf("getting path defaults: %w", err)
	}
	return raw, nil
}

// PatchPathDefaults applies a partial update to the default path configuration.
func (c *Client) PatchPathDefaults(ctx context.Context, patch json.RawMessage) error {
	if err := c.writeJSON(ctx, http.MethodPatch, c.api("/v3/config/path-defaults/patch"), patch); err != nil {
		return fmt.Errorf("patching path defaults: %w", err)
	}
	return nil
}

// PathConfigs returns every path configuration as raw JSON, across all pages.
func (c *Client) PathConfigs(ctx context.Context) ([]json.RawMessage, error) {
	items, err := listAll[json.RawMessage](ctx, c, c.api("/v3/config/paths/list"))
	if err != nil {
		return nil, fmt.Errorf("listing path configs: %w", err)
	}
	return items, nil
}

// PathConfig returns the configuration of the named path as raw JSON.
func (c *Client) PathConfig(ctx context.Context, name string) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := c.get(ctx, c.api("/v3/config/paths/get/"+escapePath(name)), &raw); err != nil {
		return nil, fmt.Errorf("getting path config %s: %w", name, err)
	}
	return raw, nil
}

// AddPathConfig creates a path configuration with the given name.
func (c *Client) AddPathConfig(ctx context.Context, name string, conf json.RawMessage) error {
	target := c.api("/v3/config/paths/add/" + escapePath(name))
	if err := c.writeJSON(ctx, http.MethodPost, target, conf); err != nil {
		return fmt.Errorf("adding path config %s: %w", name, err)
	}
	return nil
}

// PatchPathConfig applies a partial update to the named path configuration.
func (c *Client) PatchPathConfig(ctx context.Context, name string, patch json.RawMessage) error {
	target := c.api("/v3/config/paths/patch/" + escapePath(name))
	if err := c.writeJSON(ctx, http.MethodPatch, target, patch); err != nil {
		return fmt.Errorf("patching path config %s: %w", name, err)
	}
	return nil
}

// DeletePathConfig removes the named path configuration.
func (c *Client) DeletePathConfig(ctx context.Context, name string) error {
	target := c.api("/v3/config/paths/delete/" + escapePath(name))
	if err := c.call(ctx, request{method: http.MethodDelete, target: target}, nil); err != nil {
		return fmt.Errorf("deleting path config %s: %w", name, err)
	}
	return nil
}
