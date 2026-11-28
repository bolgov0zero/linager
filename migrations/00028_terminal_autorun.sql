-- +goose Up
-- A command that runs by itself when a terminal (the shell on Linux, PowerShell on Windows) of the server is opened: the server types it
-- into the shell right after the stream opens, so it works the same for every client. Empty: nothing runs. Set by an administrator.
ALTER TABLE servers ADD COLUMN terminal_autorun text NOT NULL DEFAULT '';
