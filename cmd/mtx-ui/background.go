package main

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/httpapi"
	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/store"
)

// Intervals of the background maintenance loops.
const (
	reapplyInterval      = time.Minute
	sessionSweepInterval = time.Minute
	auditPruneInterval   = 24 * time.Hour
	auditRetention       = 180 * 24 * time.Hour
	monitorPruneInterval = 24 * time.Hour
	monitorRetention     = 30 * 24 * time.Hour
)

// runBackground runs the event hub and the maintenance loops until ctx ends.
func runBackground(ctx context.Context, st *stack, logger *slog.Logger) {
	var loops sync.WaitGroup
	loops.Add(5)
	go func() {
		defer loops.Done()
		st.api.Run(ctx)
	}()
	go func() {
		defer loops.Done()
		every(ctx, reapplyInterval, func(ctx context.Context) {
			reapplyConfig(ctx, st.api, logger)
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
	go func() {
		defer loops.Done()
		every(ctx, monitorPruneInterval, func(ctx context.Context) {
			pruneMonitor(ctx, st.store, logger)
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

// reapplyConfig writes back the MediaMTX settings that mtx-ui changed and MediaMTX has since lost.
func reapplyConfig(ctx context.Context, api *httpapi.Server, logger *slog.Logger) {
	report, err := api.ReapplyConfig(ctx)
	if err != nil {
		logger.Error("reapplying MediaMTX config failed", "error", err)
		return
	}
	if !report.Changed() {
		return
	}
	logger.Info("reapplied MediaMTX config",
		"globalKeys", report.GlobalKeys, "pathDefaultKeys", report.PathDefaultKeys,
		"pathsAdded", report.PathsAdded, "pathsPatched", report.PathsPatched)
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

// pruneMonitor deletes monitoring events older than the retention period.
func pruneMonitor(ctx context.Context, st *store.Store, logger *slog.Logger) {
	deleted, err := st.PruneMonitorEvents(ctx, time.Now().Add(-monitorRetention))
	if err != nil {
		logger.Error("pruning monitoring events failed", "error", err)
		return
	}
	if deleted > 0 {
		logger.Info("pruned monitoring events", "events", deleted)
	}
}
