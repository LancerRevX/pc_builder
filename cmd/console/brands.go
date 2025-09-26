package main

import (
	"flag"
	"fmt"
	"log"
	"pcbuild/internal/database"
)

func brand(args []string) error {
	flagSet := flag.NewFlagSet("brand", flag.ExitOnError)
	flagSet.Parse(args)

	if flagSet.NArg() < 1 {
		log.Fatal("please, specify a command")
	}

	command := flagSet.Arg(0)
	switch command {
	case "list":
		err := listBrands()
		if err != nil {
			return fmt.Errorf("error listing brands: %s", err)
		}
	case "help":
		flagSet.Usage()
	default:
		log.Fatalf("invalid command \"%s\"", command)
	}

	return nil
}

func listBrands() error {
	db, err := database.Connect()
	if err != nil {
		return fmt.Errorf("error connecting to database: %s", err)
	}

	brands := []database.Brand{}
	db.Model(&brands)
	if db.Error != nil {
		return fmt.Errorf("error getting brands: %s", db.Error)
	}

	for _, brand := range brands {
		fmt.Println(brand.Name)
	}

	return nil
}
