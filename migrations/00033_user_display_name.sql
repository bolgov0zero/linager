-- +goose Up
-- The name of a person next to the login: the people of the system are known by it where a login would say little (the notice on the
-- computer that somebody is connected). Empty for a user made before it: the login stands in its place.
ALTER TABLE users ADD COLUMN display_name text NOT NULL DEFAULT '';
