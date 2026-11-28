-- +goose Up
-- Favourites of the Console: a record is a server in a mode of connection (terminal, remote desktop, Assistant). They belong to the
-- user and are kept here, so every client of the user (the desktop application, later the iPhone application) shows the same ones.
-- A server that is deleted takes its records with it; a user who may no longer see a server keeps the record, but the list hides it.
CREATE TABLE favorites (
    user_id    bigint      NOT NULL REFERENCES users(id)   ON DELETE CASCADE,
    server_id  uuid        NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    mode       text        NOT NULL CHECK (mode IN ('term','rdp','asst')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, server_id, mode)
);
