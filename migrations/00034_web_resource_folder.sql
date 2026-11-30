-- +goose Up
-- The folder of a web resource. NULL: the resource stands in the folder of the server it is opened through (what every resource did
-- before this change); a folder: it stands there, whatever the server. A folder only orders the list: the access to a resource is
-- still given to the resource itself, a folder that is given to a user does not open the resources in it.
ALTER TABLE web_resources ADD COLUMN group_id bigint REFERENCES server_groups(id) ON DELETE SET NULL;
