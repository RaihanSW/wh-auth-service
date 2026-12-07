package migration

import "database/sql"

func init() {
	Register(Migration{
		Version: "202612020001",
		Name:    "set_user_dateprocess_default",
		DBKey:   "warehouse_db",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`ALTER TABLE "User".users
				ALTER COLUMN dateprocess SET DEFAULT CURRENT_TIMESTAMP`)
			return err
		},
		Down: func(tx *sql.Tx) error {
			_, err := tx.Exec(`ALTER TABLE "User".users
				ALTER COLUMN dateprocess DROP DEFAULT`)
			return err
		},
	})
}
