-- +goose Up
-- The log of a Quick Support file: one row for a run of the program on a computer (short breaks of the connection are one row).
-- It belongs to the file and goes with it; the audit log keeps its own record and is not touched.
CREATE TABLE qs_connections (
    id          bigserial   PRIMARY KEY,
    file_id     bigint      NOT NULL REFERENCES qs_files(id) ON DELETE CASCADE,
    computer_id text        NOT NULL, -- made from the key of the run
    host        text        NOT NULL,
    username    text        NOT NULL,
    address     text        NOT NULL,
    started_at  timestamptz NOT NULL DEFAULT now(),
    seen_at     timestamptz NOT NULL DEFAULT now(),
    ended_at    timestamptz            -- NULL: connected now
);
CREATE INDEX qs_connections_file_idx ON qs_connections (file_id, started_at DESC);
CREATE INDEX qs_connections_run_idx ON qs_connections (computer_id, file_id);
