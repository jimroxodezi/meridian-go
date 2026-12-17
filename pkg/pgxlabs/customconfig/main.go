package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	// "github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
)


func main() {
	config, err := pgx.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	config.OnNotice = func(pc *pgconn.PgConn, n *pgconn.Notice) {
		log.Printf("PID: %d: Message: %s", pc.PID(), n.Message)
	}
	db := stdlib.OpenDB(*config)
	_, err = db.Exec(`DROP TABLE foo`)
	if err != nil {
		log.Fatal(err)
	}
}