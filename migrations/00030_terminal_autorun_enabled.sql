-- +goose Up
-- The autorun command of a terminal gets a switch of its own: the command stays saved while the switch is off, and the server types it
-- only when the switch is on. A server that already has a command keeps running it.
ALTER TABLE servers ADD COLUMN terminal_autorun_enabled boolean NOT NULL DEFAULT false;
UPDATE servers SET terminal_autorun_enabled = true WHERE terminal_autorun <> '';
