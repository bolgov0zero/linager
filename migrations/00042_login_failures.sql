-- +goose Up
-- Failed sign-ins, kept by the login that was typed (also one that does not exist, so a locked answer reveals nothing) and the network
-- the attempt came from (the /24 of an IPv4 address, the /64 of an IPv6 one). Five failures in a row lock that pair for a while: the
-- account itself is not locked, so a stranger cannot shut the real owner out. Rows of an hour ago are dropped as new failures come.
CREATE TABLE login_failures (
    login        text        NOT NULL,
    net          text        NOT NULL,
    failed       integer     NOT NULL DEFAULT 0,
    locked_until timestamptz,
    last_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (login, net)
);
CREATE INDEX login_failures_last ON login_failures (last_at);
