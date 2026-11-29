-- +goose Up
-- S57 (Updates and rollback): the versions the feed offered, the runs on
-- this Controller, each Node's build and failure, the settings and the
-- check's state that must survive a restart.

CREATE TABLE updates_versions (
  version      TEXT PRIMARY KEY,
  channel      TEXT NOT NULL CHECK (channel IN ('stable', 'beta')),
  published_at INTEGER NOT NULL,
  notes        TEXT NOT NULL,
  key_id       TEXT NOT NULL CHECK (length(key_id) = 16),
  found_at     INTEGER NOT NULL,
  told_at      INTEGER,
  skipped_at   INTEGER,
  pulled_at    INTEGER,
  held_at      INTEGER
) STRICT;

CREATE TABLE updates_refused (
  version TEXT PRIMARY KEY,
  fault   TEXT NOT NULL CHECK (fault IN ('unsigned', 'bad_version', 'no_platform', 'format', 'malformed')),
  at      INTEGER NOT NULL
) STRICT;

CREATE TABLE updates_runs (
  id           TEXT PRIMARY KEY,
  from_version TEXT NOT NULL,
  to_version   TEXT NOT NULL,
  cause        TEXT NOT NULL CHECK (cause IN ('window', 'now', 'rollback')),
  started_at   INTEGER NOT NULL,
  ended_at     INTEGER NOT NULL,
  outcome      TEXT NOT NULL CHECK (outcome IN ('passed', 'rolled_back')),
  reason       TEXT CHECK (reason IN ('trial_failed', 'backup_failed', 'not_started', 'admin')),
  timed_out    INTEGER NOT NULL DEFAULT 0 CHECK (timed_out IN (0, 1)),
  backup       TEXT,
  space_folder TEXT,
  space_short  INTEGER CHECK (space_short > 0),
  announced_at INTEGER,
  CHECK ((outcome = 'passed') = (reason IS NULL)),
  CHECK ((space_folder IS NULL) = (space_short IS NULL)),
  CHECK (space_short IS NULL OR reason = 'backup_failed')
) STRICT;

CREATE INDEX updates_runs_ended ON updates_runs (ended_at);
CREATE INDEX updates_runs_unannounced ON updates_runs (id) WHERE announced_at IS NULL;

CREATE TABLE updates_node_failures (
  node_id    BLOB PRIMARY KEY REFERENCES nodes_node (id) ON DELETE CASCADE,
  version    TEXT NOT NULL,
  failure    TEXT NOT NULL CHECK (failure IN ('no_space', 'download_failed', 'verify_failed', 'swap_failed', 'trial_failed')),
  at         INTEGER NOT NULL
) STRICT;

CREATE TABLE updates_node_builds (
  node_id      BLOB PRIMARY KEY REFERENCES nodes_node (id) ON DELETE CASCADE,
  version      TEXT NOT NULL,
  os           TEXT NOT NULL,
  arch         TEXT NOT NULL,
  install_kind TEXT NOT NULL CHECK (install_kind IN ('dev', 'tarball', 'deb', 'rpm', 'msi', 'zip', 'app', 'docker', 'appimage')),
  seen_at      INTEGER NOT NULL
) STRICT;

CREATE TABLE updates_settings (
  id       INTEGER PRIMARY KEY CHECK (id = 1),
  install  TEXT CHECK (install IN ('automatic', 'tell')),
  versions TEXT CHECK (versions IN ('stable', 'beta')),
  wait_s   INTEGER CHECK (wait_s BETWEEN 0 AND 2592000)
) STRICT;

CREATE TABLE updates_state (
  id            INTEGER PRIMARY KEY CHECK (id = 1),
  etag          TEXT NOT NULL DEFAULT '',
  last_ok_at    INTEGER,
  failing_since INTEGER,
  failures      INTEGER NOT NULL DEFAULT 0 CHECK (failures >= 0),
  limited_until INTEGER,
  space_version TEXT,
  space_short   INTEGER CHECK (space_short > 0),
  space_folder  TEXT,
  space_at      INTEGER,
  CHECK ((space_version IS NULL) = (space_short IS NULL)
     AND (space_version IS NULL) = (space_folder IS NULL)
     AND (space_version IS NULL) = (space_at IS NULL))
) STRICT;
