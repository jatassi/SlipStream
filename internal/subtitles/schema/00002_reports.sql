-- +goose Up
-- S47 (Subtitle reports). One open report per Item and Wanted Language,
-- shared by every Member who reports it. The stage is derived (ADR 0020).
-- A closed report outlives its Work, so a Member's reports for the day
-- still count once it is deleted.
CREATE TABLE subtitles_report (
    id BLOB PRIMARY KEY NOT NULL,
    item_id BLOB REFERENCES works_item (id) ON DELETE SET NULL,
    work_id BLOB REFERENCES works_work (id) ON DELETE SET NULL,
    language TEXT NOT NULL CHECK (language <> ''),
    forced INTEGER NOT NULL CHECK (forced IN (0, 1)),
    again INTEGER NOT NULL CHECK (again IN (0, 1)),
    opened_at INTEGER NOT NULL,
    needs_you_at INTEGER,
    closed_at INTEGER,
    closed TEXT CHECK (closed IN ('fixed', 'by_admin', 'left')),
    closed_by BLOB REFERENCES identity_account (id) ON DELETE SET NULL,
    note TEXT CHECK (length(note) BETWEEN 1 AND 200),
    CHECK ((closed_at IS NULL) = (closed IS NULL)),
    CHECK (closed_at IS NOT NULL OR (item_id IS NOT NULL AND work_id IS NOT NULL)),
    CHECK (closed = 'by_admin' OR (closed_by IS NULL AND note IS NULL)),
    CHECK (needs_you_at IS NULL OR needs_you_at >= opened_at)
) STRICT;
CREATE UNIQUE INDEX subtitles_report_open ON subtitles_report (item_id, language, forced) WHERE closed_at IS NULL;
CREATE INDEX subtitles_report_fixed ON subtitles_report (item_id, language, forced, closed_at) WHERE closed = 'fixed';
CREATE INDEX subtitles_report_work ON subtitles_report (work_id) WHERE closed_at IS NULL;

CREATE TABLE subtitles_report_member (
    report_id BLOB NOT NULL REFERENCES subtitles_report (id) ON DELETE CASCADE,
    account_id BLOB NOT NULL REFERENCES identity_account (id) ON DELETE CASCADE,
    problem TEXT NOT NULL CHECK (problem IN ('out_of_sync', 'wrong_language', 'wrong_item', 'bad_text', 'missing')),
    note TEXT CHECK (length(note) BETWEEN 1 AND 200),
    filed_at INTEGER NOT NULL,
    opened INTEGER NOT NULL CHECK (opened IN (0, 1)),
    PRIMARY KEY (report_id, account_id)
) STRICT, WITHOUT ROWID;
CREATE UNIQUE INDEX subtitles_report_member_opener ON subtitles_report_member (report_id) WHERE opened = 1;
CREATE INDEX subtitles_report_member_day ON subtitles_report_member (account_id, filed_at) WHERE opened = 1;

CREATE TABLE subtitles_report_file (
    report_id BLOB NOT NULL REFERENCES subtitles_report (id) ON DELETE CASCADE,
    file_id BLOB NOT NULL REFERENCES subtitles_file (file_id) ON DELETE CASCADE,
    state TEXT NOT NULL CHECK (state IN ('searching', 'fixed', 'stuck')),
    reason TEXT CHECK (reason IN ('reported_again', 'has_subtitle', 'not_wanted')),
    replaced_at INTEGER,
    earlier_attempt BLOB,
    PRIMARY KEY (report_id, file_id),
    CHECK (reason IS NULL OR state = 'stuck'),
    CHECK ((reason IS 'reported_again') = (replaced_at IS NOT NULL)),
    CHECK (earlier_attempt IS NULL OR state = 'searching')
) STRICT, WITHOUT ROWID;
CREATE INDEX subtitles_report_file_file ON subtitles_report_file (file_id);

ALTER TABLE subtitles_tried ADD COLUMN reporter_id BLOB REFERENCES identity_account (id) ON DELETE SET NULL
    CHECK (reporter_id IS NULL OR outcome = 'marked_bad');

ALTER TABLE subtitles_settings ADD COLUMN reports_per_day INTEGER CHECK (reports_per_day BETWEEN 0 AND 50);
ALTER TABLE subtitles_settings ADD COLUMN report_again_seconds INTEGER CHECK (report_again_seconds BETWEEN 86400 AND 2592000);
