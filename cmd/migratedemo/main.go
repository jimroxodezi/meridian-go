package main

import (
	"fmt"
	"log"
	"os"

	"github.com/jimroxodezi/dbprac/internal/db"
)

func main() {
	if err := db.Run(os.Getenv("DATABASE_URL")); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Migrations are up to date")
}
