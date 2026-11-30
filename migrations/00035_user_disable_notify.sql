-- +goose Up
-- disabled: the account stays (its role, its access, its keys and its history) but nobody can sign in with it; an administrator turns
-- it off and on. notify_connect: while this user is connected to a Windows computer through the Assistant, the computer shows a notice
-- ("somebody is connected") to the person at it. Off until an administrator turns it on.
ALTER TABLE users ADD COLUMN disabled       boolean NOT NULL DEFAULT false;
ALTER TABLE users ADD COLUMN notify_connect boolean NOT NULL DEFAULT false;
