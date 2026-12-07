package migration

import "database/sql"

func init() {
	Register(Migration{
		Version: "202612070001",
		Name:    "set_role_dateprocess_default",
		DBKey:   "warehouse_db",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`ALTER TABLE "User".roles
				ALTER COLUMN dateprocess SET DEFAULT CURRENT_TIMESTAMP`)
			return err
		},
		Down: func(tx *sql.Tx) error {
			_, err := tx.Exec(`ALTER TABLE "User".roles
				ALTER COLUMN dateprocess DROP DEFAULT`)
			return err
		},
	})
}
