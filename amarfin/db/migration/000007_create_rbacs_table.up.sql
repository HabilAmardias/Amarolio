CREATE TABLE IF NOT EXISTS rbacs(
    id INTEGER PRIMARY KEY,
    role_id INTEGER REFERENCES roles(id) NOT NULL,
    privilege_id INTEGER REFERENCES privileges(id) NOT NULL,
    resource_id INTEGER REFERENCES resources(id) NOT NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    updated_at INTEGER NOT NULL DEFAULT (unixepoch('now')), -- unix
    deleted_at INTEGER -- unix
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_role_privilege_resource_unique
ON rbacs(role_id, privilege_id, resource_id);

INSERT INTO rbacs(role_id, privilege_id, resource_id)
VALUES
-- user
(1, 1, 1), -- user can create transaction
(1, 1, 3), -- user can create transaction scheduler
(1, 2, 1), -- user can delete their own transaction
(1, 2, 3), -- user can delete their own transaction scheduler
(1, 4, 1), -- user can update their own transaction
(1, 4, 3), -- user can update their own transaction scheduler
(1, 6, 1), -- user can read their own transaction
(1, 6, 3), -- user can read their own transaction scheduler
(1, 7, 2), -- user can read all transaction category
-- admin
(2, 1, 2), -- admin can create transaction category
(2, 3, 2), -- admin can delete all transaction category
(2, 5, 2), -- admin can update all transaction category
(2, 7, 2), -- admin can read all transaction category
(2, 1, 4), -- admin can create role
(2, 3, 4), -- admin can delete all role
(2, 5, 4), -- admin can update all role
(2, 7, 4), -- admin can read all role
(2, 1, 5), -- admin can create privilege
(2, 3, 5), -- admin can delete all privilege
(2, 5, 5), -- admin can update all privilege
(2, 7, 5), -- admin can read all privilege
(2, 1, 6), -- admin can create rbac
(2, 3, 6), -- admin can delete all rbac
(2, 5, 6), -- admin can update all rbac
(2, 7, 6), -- admin can read all rbac
(2, 5, 7) -- admin can update all user
ON CONFLICT(role_id, privilege_id, resource_id) DO NOTHING;
