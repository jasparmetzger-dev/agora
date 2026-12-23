package main

import (
	"log"

	"github.com/jasparmetzger-dev/agora/cmd/database"
	"github.com/jasparmetzger-dev/agora/conf"
)

func main() {

	if err := conf.Validate(); err != nil {
		log.Fatal(err)
	}

	//init db
	db, err := database.NewPool(conf.DATABASE_URL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	var q *database.Queries = database.New(db)

	log.Fatal(newRouter(q).Run(conf.BACKEND_PORT))
}
