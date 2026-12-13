package migratedemo

import (
	"fmt"
	"log"
	"os"

	"github.com/jimroxodezi/dbprac/internal/migrations"
)

func main() {
	if err := migrations.Run(os.Getenv("DATABASE_URL")); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Migrations are up to date")
}