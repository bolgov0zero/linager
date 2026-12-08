-- +goose Up
-- The TLS key exchange of the last request of a client ("X25519MLKEM768" is the hybrid post-quantum one), shown in
-- Settings, "Clients". Empty: not seen since the column exists.
ALTER TABLE devices ADD COLUMN last_kex text NOT NULL DEFAULT '';
