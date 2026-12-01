-- +goose Up
-- The extra keyboard of the iPhone application (the bar over the keyboard in a terminal): the blocks of four keys a user made and the two blocks
-- that stand on the bar. They belong to the user and are kept here, so every phone of the user shows the same set. The server keeps the
-- document as it is sent (it checks its shape, not the meaning of the keys: a newer application may know more keys).
CREATE TABLE user_keyboard (
    user_id    bigint      PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    data       jsonb       NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
