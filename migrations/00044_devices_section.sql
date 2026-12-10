-- +goose Up
-- The Console is open to every operator; the Devices section (the list and the page of a device) is given separately.
-- The operators that exist keep it. It means nothing for the other roles.
ALTER TABLE users ADD COLUMN devices_section boolean NOT NULL DEFAULT true;
