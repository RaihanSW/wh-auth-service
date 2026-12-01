package migration

import "database/sql"

func init() {
	Register(Migration{
		Version: "202612010001",
		Name:    "add_user_role_audit_columns",
		DBKey:   "warehouse_db",
		Up: func(tx *sql.Tx) error {
			stmts := []string{
				`ALTER TABLE "User".users
					ADD COLUMN IF NOT EXISTS dateprocess TIMESTAMP,
					ADD COLUMN IF NOT EXISTS created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
					ADD COLUMN IF NOT EXISTS created_by VARCHAR(64),
					ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP,
					ADD COLUMN IF NOT EXISTS updated_by VARCHAR(64)`,
				`ALTER TABLE "User".roles
					ADD COLUMN IF NOT EXISTS dateprocess TIMESTAMP,
					ADD COLUMN IF NOT EXISTS created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
					ADD COLUMN IF NOT EXISTS created_by VARCHAR(64),
					ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP,
					ADD COLUMN IF NOT EXISTS updated_by VARCHAR(64)`,
			}
			for _, stmt := range stmts {
				if _, err := tx.Exec(stmt); err != nil {
					return err
				}
			}
			return nil
		},
		Down: func(tx *sql.Tx) error {
			stmts := []string{
				`ALTER TABLE "User".users
					DROP COLUMN IF EXISTS updated_by,
					DROP COLUMN IF EXISTS updated_at,
					DROP COLUMN IF EXISTS created_by,
					DROP COLUMN IF EXISTS created_at,
					DROP COLUMN IF EXISTS dateprocess`,
				`ALTER TABLE "User".roles
					DROP COLUMN IF EXISTS updated_by,
					DROP COLUMN IF EXISTS updated_at,
					DROP COLUMN IF EXISTS created_by,
					DROP COLUMN IF EXISTS created_at,
					DROP COLUMN IF EXISTS dateprocess`,
			}
			for _, stmt := range stmts {
				if _, err := tx.Exec(stmt); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
