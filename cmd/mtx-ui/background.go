package main

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/httpapi"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// Intervals of the background maintenance loops.
const (
	channelReconcileInterval = time.Minute
	sessionSweepInterval     = time.Minute
	auditPruneInterval       = 24 * time.Hour
	auditRetention           = 180 * 24 * time.Hour
)

// runBackground runs the event hub and the maintenance loops until ctx ends.
func runBackground(ctx context.Context, st *stack, logger *slog.Logger) {
	var loops sync.WaitGroup
	loops.Add(4)
	go func() {
		defer loops.Done()
		st.api.Run(ctx)
	}()
	go func() {
		defer loops.Done()
		every(ctx, channelReconcileInterval, func(ctx context.Context) {
			reconcileChannels(ctx, st.api, logger)
		})
	}()
	go func() {
		defer loops.Done()
		every(ctx, sessionSweepInterval, func(ctx context.Context) {
			sweepSessions(ctx, st.auth, logger)
		})
	}()
	go func() {
		defer loops.Done()
		every(ctx, auditPruneInterval, func(ctx context.Context) {
			pruneAudit(ctx, st.store, logger)
		})
	}()
	loops.Wait()
}

// every runs step now and then again after each interval until ctx ends.
func every(ctx context.Context, interval time.Duration, step func(context.Context)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		step(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// reconcileChannels restores MediaMTX path configs that MediaMTX lost on restart.
func reconcileChannels(ctx context.Context, api *httpapi.Server, logger *slog.Logger) {
	added, err := api.ReconcileChannels(ctx)
	if err != nil {
		logger.Error("reconciling channels failed", "error", err)
		return
	}
	if added > 0 {
		logger.Info("restored MediaMTX path configs", "count", added)
	}
}

// sweepSessions deletes expired sessions and pending flows.
func sweepSessions(ctx context.Context, svc *auth.Service, logger *slog.Logger) {
	if err := svc.Sweep(ctx); err != nil {
		logger.Error("sweeping sessions failed", "error", err)
	}
}

// pruneAudit deletes audit entries older than the retention period.
func pruneAudit(ctx context.Context, st *store.Store, logger *slog.Logger) {
	deleted, err := st.PruneAudit(ctx, time.Now().Add(-auditRetention))
	if err != nil {
		logger.Error("pruning audit log failed", "error", err)
		return
	}
	if deleted > 0 {
		logger.Info("pruned audit log", "entries", deleted)
	}
}
