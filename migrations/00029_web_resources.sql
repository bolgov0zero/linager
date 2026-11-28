-- +goose Up
-- Web resources through the intermediary: a web interface that only a server can reach (Grafana on 127.0.0.1, a router of the
-- office) is opened by a person through the Linager server and the agent of that server. The intermediary is turned on per server
-- (an administrator); the list of the allowed addresses is optional, an empty one allows every address.
ALTER TABLE servers ADD COLUMN proxy_enabled boolean NOT NULL DEFAULT false;
ALTER TABLE servers ADD COLUMN proxy_allow   text    NOT NULL DEFAULT '';

-- A resource belongs to the server it is opened through. The last check (a GET made by the agent) is kept, only the last one.
CREATE TABLE web_resources (
    id          bigserial   PRIMARY KEY,
    server_id   uuid        NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    name        text        NOT NULL,
    icon        text        NOT NULL DEFAULT 'globe',
    address     text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    check_state text        NOT NULL DEFAULT 'unknown' CHECK (check_state IN ('unknown','ok','warn','crit')),
    check_code  integer,
    check_text  text        NOT NULL DEFAULT '',
    check_ms    integer,
    checked_at  timestamptz
);
CREATE INDEX web_resources_server ON web_resources (server_id);

-- The access is given to each resource separately and is not implied by the access to its server. Administrators open every resource.
CREATE TABLE web_resource_access (
    resource_id bigint NOT NULL REFERENCES web_resources(id) ON DELETE CASCADE,
    user_id     bigint NOT NULL REFERENCES users(id)         ON DELETE CASCADE,
    PRIMARY KEY (resource_id, user_id)
);
CREATE INDEX web_resource_access_user ON web_resource_access (user_id);

-- Favourites of the Console for the web resources (a resource is a record of the mode "Web"); they belong to the user.
CREATE TABLE web_favorites (
    user_id     bigint      NOT NULL REFERENCES users(id)         ON DELETE CASCADE,
    resource_id bigint      NOT NULL REFERENCES web_resources(id) ON DELETE CASCADE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, resource_id)
);
