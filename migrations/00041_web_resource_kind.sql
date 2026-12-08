-- +goose Up
-- A resource is a web page or a TCP port: a port of the device of the resource, or of any host that the device can reach. The address of
-- a TCP resource is host:port; local_port is the port the application would like to listen on at the computer of the person (0: any).
ALTER TABLE web_resources ADD COLUMN kind text NOT NULL DEFAULT 'web' CHECK (kind IN ('web','tcp'));
ALTER TABLE web_resources ADD COLUMN local_port integer NOT NULL DEFAULT 0 CHECK (local_port BETWEEN 0 AND 65535);
