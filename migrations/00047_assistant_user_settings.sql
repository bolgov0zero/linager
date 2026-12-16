-- +goose Up
-- The picture settings of the Assistant belong to the account now: one set for every computer and every client of a
-- person. The settings kept per computer (servers.assistant) are not read any more.
ALTER TABLE users ADD COLUMN assistant jsonb NOT NULL DEFAULT '{}';
