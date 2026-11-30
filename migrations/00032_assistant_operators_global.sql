-- +goose Up
-- The number of operators per session of the Assistant is one setting of the whole system now (the key assistant_operators of the
-- table settings, one operator until it is changed), not a setting of a computer: the values that were kept per computer are dropped.
UPDATE servers SET assistant = assistant - 'sessions' WHERE jsonb_exists(assistant, 'sessions');
