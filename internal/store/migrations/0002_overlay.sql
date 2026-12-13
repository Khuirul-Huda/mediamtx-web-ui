-- Settings that mtx-ui changed in MediaMTX. mtx-ui writes them back after a MediaMTX restart.
CREATE TABLE mtx_overlay (
    scope TEXT NOT NULL CHECK (scope IN ('global', 'pathdefaults', 'path')),
    name  TEXT NOT NULL DEFAULT '',
    key   TEXT NOT NULL,
    value BLOB NOT NULL,
    base  BLOB,
    PRIMARY KEY (scope, name, key)
);
