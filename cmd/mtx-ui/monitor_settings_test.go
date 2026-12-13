package main

import "testing"

func TestHookBaseDefaultsToTheCallbackListener(t *testing.T) {
	cfg := mustParse(t, fakeEnv{})

	if got := cfg.monitorHookBase(); got != "http://127.0.0.1:9180" {
		t.Errorf("hook base = %q, want the callback listener", got)
	}
}

func TestHookBaseComesFromTheEnvironment(t *testing.T) {
	cfg := mustParse(t, fakeEnv{envHookBaseURL: "http://mtx-ui.internal:9180"})

	if got := cfg.monitorHookBase(); got != "http://mtx-ui.internal:9180" {
		t.Errorf("hook base = %q, want the environment value", got)
	}
}

func TestHookBaseFlagBeatsTheEnvironment(t *testing.T) {
	cfg := mustParse(t, fakeEnv{envHookBaseURL: "http://env:9180"}, "--hook-base-url", "http://flag:9180")

	if got := cfg.monitorHookBase(); got != "http://flag:9180" {
		t.Errorf("hook base = %q, want the flag value", got)
	}
}

func TestHookBaseWithCharactersMediaMTXWouldSplitIsRefused(t *testing.T) {
	cfg := mustParse(t, fakeEnv{}, "--hook-base-url", "http://host:9180/a b")

	if err := checkHookBase(cfg); err == nil {
		t.Error("checkHookBase accepted a base URL with a space")
	}
}

func TestHookBaseWhenUnsetPassesValidation(t *testing.T) {
	cfg := mustParse(t, fakeEnv{})

	if err := checkHookBase(cfg); err != nil {
		t.Errorf("checkHookBase = %v, want nil for the default", err)
	}
}
