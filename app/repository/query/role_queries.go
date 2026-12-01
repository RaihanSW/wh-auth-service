package query

const InsertRole = `
INSERT INTO "User".roles (name, created_by)
VALUES ($1, $2)
RETURNING id;
`

const GetRoleByID = `
SELECT id, name, dateprocess, created_at, created_by, updated_at, updated_by
FROM "User".roles
WHERE id = $1;
`

const GetRolesList = `
SELECT id, name, dateprocess, created_at, created_by, updated_at, updated_by
FROM "User".roles
ORDER BY dateprocess;
`

const UpdateRoleByID = `
UPDATE "User".roles
SET name = $1,
	dateprocess = $2,
	updated_at = CURRENT_TIMESTAMP,
	updated_by = $3
WHERE id = $4;
`

const DeleteRoleByID = `
DELETE FROM "User".roles
WHERE id = $1;
`
