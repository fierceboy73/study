package simple_connection

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func Create_Table(ctx context.Context, conn *pgx.Conn) error {
	sqlQuery := `
	CREATE TABLE IF NOT EXISTS books (
		id SERIAL PRIMARY KEY,
		title VARCHAR(200) NOT NULL,
		author VARCHAR(50) NOT NULL,
		pages INT,
		is_read BOOLEAN NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
		read_at TIMESTAMP WITH TIME ZONE DEFAULT NULL
	);
	`

	_, err := conn.Exec(ctx, sqlQuery)
	if err != nil {
		return err
	}
	return nil
}
