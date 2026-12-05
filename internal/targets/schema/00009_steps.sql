-- +goose Up
-- S45 (Remux and added audio on downloads): what a Target does to each
-- file it downloads. A Target with any choice on has a row here. version
-- rises each time a choice changes, never for Run on. since is when the
-- choices last turned on: only a file that lands after it adjusts on its
-- own.
CREATE TABLE targets_steps (
    target_id BLOB PRIMARY KEY NOT NULL REFERENCES targets_target (id) ON DELETE CASCADE,
    version INTEGER NOT NULL CHECK (version >= 1),
    since INTEGER NOT NULL,
    container TEXT NOT NULL DEFAULT 'keep' CHECK (container IN ('keep', 'mkv', 'mp4')),
    drop_languages INTEGER NOT NULL DEFAULT 0 CHECK (drop_languages IN (0, 1)),
    drop_commentary INTEGER NOT NULL DEFAULT 0 CHECK (drop_commentary IN (0, 1)),
    add_stereo INTEGER NOT NULL DEFAULT 0 CHECK (add_stereo IN (0, 1)),
    add_ac3 INTEGER NOT NULL DEFAULT 0 CHECK (add_ac3 IN (0, 1)),
    dv7_to_81 INTEGER NOT NULL DEFAULT 0 CHECK (dv7_to_81 IN (0, 1)),
    loudness_lufs REAL NOT NULL DEFAULT -24 CHECK (loudness_lufs BETWEEN -70 AND -5),
    true_peak_db REAL NOT NULL DEFAULT -2 CHECK (true_peak_db BETWEEN -9 AND 0),
    loudness_range REAL NOT NULL DEFAULT 7 CHECK (loudness_range BETWEEN 1 AND 50),
    stereo_kbps INTEGER NOT NULL DEFAULT 192 CHECK (stereo_kbps BETWEEN 96 AND 320),
    ac3_kbps INTEGER NOT NULL DEFAULT 640 CHECK (ac3_kbps BETWEEN 192 AND 640),
    run_on_node_id BLOB REFERENCES nodes_node (id) ON DELETE SET NULL,
    CHECK (container <> 'keep' OR drop_languages OR drop_commentary OR add_stereo OR add_ac3 OR dv7_to_81)
) STRICT;
CREATE INDEX targets_steps_run_on ON targets_steps (run_on_node_id) WHERE run_on_node_id IS NOT NULL;
