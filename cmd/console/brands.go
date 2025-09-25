package main

import (
	"flag"
	"fmt"
	"log"
	"pcbuilder/internal/database"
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
	err := database.Connect()
	if err != nil {
		return fmt.Errorf("error connecting to database: %s", err)
	}
	defer database.Close()

	brands, err := database.GetBrands()
	if err != nil {
		return fmt.Errorf("error getting brands: %s", brands)
	}

	for _, brand := range brands {
		fmt.Println(brand.Name)
	}

	return nil
}
