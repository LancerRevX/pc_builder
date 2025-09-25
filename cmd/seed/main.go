package main

import (
	"log"
	"pcbuilder/internal/database"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	err := database.Connect()
	if err != nil {
		log.Fatal("error connecting to database: ", err)
	}

	err = loadBrands(database.Db)
	if err != nil {
		log.Fatal("error loading brands: ", err)
	}

	err = loadShops(database.Db)
	if err != nil {
		log.Fatal("error loading shops: ", err)
	}
}