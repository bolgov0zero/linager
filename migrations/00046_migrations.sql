-- +goose Up
-- Moving devices to another Linager server (docs/ru/migration.md). The source keeps the job of every device it was told
-- to move; the target keeps what it expects: the key of the agent and what the device had at the source.

-- The source. No reference to servers: the row stays when the device is gone, so that the progress can be shown.
CREATE TABLE migration_jobs (
    server_id   uuid        PRIMARY KEY,
    attempt     text        NOT NULL,
    name        text        NOT NULL,
    pubkey      bytea       NOT NULL,
    os          text        NOT NULL DEFAULT '',
    target      text        NOT NULL DEFAULT '', -- the name of the target, for the screens
    target_id   text        NOT NULL DEFAULT '',
    address     text        NOT NULL,
    fingerprint text        NOT NULL,
    history     boolean     NOT NULL DEFAULT false,
    state       text        NOT NULL DEFAULT 'waiting'
        CHECK (state IN ('waiting','check','register','history','switching','done','failed','canceled')),
    progress    integer     NOT NULL DEFAULT 0, -- percent of the history
    error       text        NOT NULL DEFAULT '',
    created_by  text        NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    expires_at  timestamptz NOT NULL
);

-- The target. server_id is chosen before the device exists: the history comes first and is stored under it, the row in
-- servers is made when the agent connects.
CREATE TABLE migration_expected (
    agent_pubkey bytea       PRIMARY KEY,
    server_id    uuid        NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    passport     jsonb       NOT NULL,
    events       jsonb       NOT NULL DEFAULT '[]',
    joined       boolean     NOT NULL DEFAULT false,
    arrived_at   timestamptz,
    created_by   text        NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL
);

-- +goose Down
DROP TABLE migration_expected;
DROP TABLE migration_jobs;
