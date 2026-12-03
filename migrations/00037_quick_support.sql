-- +goose Up
-- Quick Support: a program a person starts on a Windows computer to be helped once, without installing the agent. The administrator
-- issues the files; the computers that run them are not stored at all (they live in the memory of the server while they are
-- connected). The tags of Quick Support are their own list: they say which operators see which computers and have nothing to do with
-- the tags of the servers, so a grant given for Quick Support never opens a server.
CREATE TABLE qs_tags (
    id         bigserial   PRIMARY KEY,
    name       text        NOT NULL,
    color      text        NOT NULL DEFAULT 'gray',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX qs_tags_name_lower_key ON qs_tags (lower(name));

-- An issued file. The secret inside it is not stored: it is derived from the key of the server, the id and the nonce, so the same file
-- can be downloaded again while a copy of the database alone gives nobody a working secret. A revoked file stays in the list.
CREATE TABLE qs_files (
    id         bigserial   PRIMARY KEY,
    label      text        NOT NULL,
    server     text        NOT NULL, -- host:port of the agent port written into the file
    nonce      bytea       NOT NULL,
    created_by text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    revoked_by text        NOT NULL DEFAULT ''
);

CREATE TABLE qs_file_tags (
    file_id bigint NOT NULL REFERENCES qs_files(id) ON DELETE CASCADE,
    tag_id  bigint NOT NULL REFERENCES qs_tags(id)  ON DELETE CASCADE,
    PRIMARY KEY (file_id, tag_id)
);

-- The tags of Quick Support an operator was given (with the right "quicksupport", kept with the modules).
CREATE TABLE user_qs_tags (
    user_id bigint NOT NULL REFERENCES users(id)   ON DELETE CASCADE,
    tag_id  bigint NOT NULL REFERENCES qs_tags(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, tag_id)
);
