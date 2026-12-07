package query

const CheckUsernameExist = `
SELECT uid
FROM "User".users
WHERE username = $1;
`

const CheckEmailExist = `
SELECT uid
FROM "User".users
WHERE email = $1;
`

const InsertUser = `
INSERT INTO "User".users
	(first_name, last_name, username, email, role_id, password, created_by)
VALUES
	($1, $2, $3, $4, $5, $6, $7)
RETURNING uid;
`

const GetUserByUsername = `
SELECT uid, first_name, last_name, username, email, role_id, password, dateprocess,
	created_at, created_by, updated_at, updated_by
FROM "User".users
WHERE username = $1;
`

const GetUserList = `
SELECT users.uid, users.first_name, users.last_name, users.username, users.email,
	users.role_id, users.password, users.dateprocess, users.created_at, users.created_by,
	users.updated_at, users.updated_by, roles.name AS roles_name
FROM "User".users AS users
LEFT JOIN "User".roles AS roles ON users.role_id = roles.id
ORDER BY users.dateprocess DESC;
`

const GetUserByUID = `
SELECT uid, first_name, last_name, username, email, role_id, password, dateprocess,
	created_at, created_by, updated_at, updated_by
FROM "User".users
WHERE uid = $1;
`

const UpdateUserByUID = `
UPDATE "User".users
SET first_name = $1,
	last_name = $2,
	username = $3,
	email = $4,
	role_id = $5,
	password = $6,
	dateprocess = $7,
	updated_at = CURRENT_TIMESTAMP,
	updated_by = $8
WHERE uid = $9;
`

const DeleteUserByUID = `
DELETE FROM "User".users
WHERE uid = $1;
`
