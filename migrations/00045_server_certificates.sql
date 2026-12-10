-- +goose Up
-- The server certificates and the CA of the agents can be replaced (Settings, Certificates). What every agent and every
-- application used last tells who has moved: the number of the server certificate of the connection (1 for the one of
-- the installation) and, for an agent, the number of the CA that issued its certificate and when that one runs out.
ALTER TABLE servers ADD COLUMN cert_not_after timestamptz;
ALTER TABLE servers ADD COLUMN cert_ca integer NOT NULL DEFAULT 0;
ALTER TABLE servers ADD COLUMN server_generation integer NOT NULL DEFAULT 0;
ALTER TABLE devices ADD COLUMN server_generation integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE devices DROP COLUMN server_generation;
ALTER TABLE servers DROP COLUMN server_generation;
ALTER TABLE servers DROP COLUMN cert_ca;
ALTER TABLE servers DROP COLUMN cert_not_after;
