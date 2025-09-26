package initdb

import (
	_ "embed"
	"flag"
	"fmt"
	"log"
	"pcbuild/internal/database"
)

//go:embed json/brands.json
var brandsJson []byte

//go:embed json/shops.json
var shopsJson []byte

func CommandLine(args []string) error {
	flagSet := flag.NewFlagSet("initdb", flag.ExitOnError)
	flagSet.Parse(args)

	db, err := database.Connect()
	if err != nil {
		return fmt.Errorf("error connecting to database: %v", err)
	}

	err = db.Migrator().DropTable(&database.Brand{}, &database.Shop{}, &database.Part{})
	if err != nil {
		return fmt.Errorf("error dropping tables: %v", err)
	}
	err = db.AutoMigrate(&database.Brand{}, &database.Shop{}, &database.Part{}, &database.CPU{})
	if err != nil {
		return fmt.Errorf("error migrating: %v", err)
	}

	err = loadBrands(db)
	if err != nil {
		return fmt.Errorf("error loading brands: %v", err)
	}

	err = loadShops(db)
	if err != nil {
		return fmt.Errorf("error loading shops: %v", err)
	}

	log.Print("Successfully initialized database")
	return nil
}
