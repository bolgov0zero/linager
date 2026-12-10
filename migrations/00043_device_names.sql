-- +goose Up
-- A device may be shown under a name an administrator gave it: such a name no longer follows the name of the host.
ALTER TABLE servers ADD COLUMN name_custom boolean NOT NULL DEFAULT false;
-- The Devices section lists every device by name: there is no own order and nothing to take off the list.
DROP TABLE dashboard_items;
DROP TABLE dashboards;
