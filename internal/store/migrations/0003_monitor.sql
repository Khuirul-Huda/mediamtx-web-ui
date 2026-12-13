-- Monitoring: a channel can be monitored, and each connect, viewer or segment event is kept for 30 days.
ALTER TABLE channels ADD COLUMN monitored INTEGER NOT NULL DEFAULT 0 CHECK (monitored IN (0, 1));

CREATE TABLE monitor_events (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    path    TEXT NOT NULL,
    event   TEXT NOT NULL,
    at      INTEGER NOT NULL,
    details TEXT NOT NULL DEFAULT '{}'
);

CREATE INDEX monitor_events_path_id ON monitor_events (path, id);
