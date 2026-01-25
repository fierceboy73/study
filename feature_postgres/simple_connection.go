package simple_connection

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func CheckConnection() error {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://postgres:1234@localhost:5432/postgres")
	if err != nil {
		panic(err)
	}

	if err := conn.Ping(ctx); err != nil {
		panic(err)
	}

	return err

}
