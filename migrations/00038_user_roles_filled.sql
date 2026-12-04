-- +goose Up
-- A user without a role row used to count as an administrator. It now has no right at all, so the rows that are missing are
-- written once, as what those accounts were until now, and each one is left in the audit log to be looked at.
WITH filled AS (
    INSERT INTO user_roles (user_id, role_id)
    SELECT u.id, r.id FROM users u CROSS JOIN roles r
    WHERE r.name = 'admin' AND NOT EXISTS (SELECT 1 FROM user_roles ur WHERE ur.user_id = u.id)
    RETURNING user_id
)
INSERT INTO audit_log (actor, action, target_type, target_id, target_name, details)
SELECT 'system', 'user.role.restored', 'user', u.id::text, u.login, '{"role":"admin"}'::jsonb
FROM filled f JOIN users u ON u.id = f.user_id;
