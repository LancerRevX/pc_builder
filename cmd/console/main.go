package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"pcbuild/cmd/console/initdb"
	"pcbuild/cmd/console/addpart"
)

func main() {
	flag.Usage = func() {
		fmt.Println("pcbuilder <command> [options]")
		fmt.Println("the commands are:")
		fmt.Println("brands - list all brands")
		flag.PrintDefaults()
	}

	if len(os.Args) < 2 {
		log.Fatal("please, specify a command")
	}

	command := os.Args[1]
	switch command {
	case "add":
		err := addpart.CommandLine(os.Args[2:])
		if err != nil {
			log.Fatal("error adding part: ", err)
		}
	case "brand":
		err := brand(os.Args[2:])
		if err != nil {
			log.Fatal("error listing brands: ", err)
		}
	case "initdb":
		err := initdb.CommandLine(os.Args[2:])
		if err != nil {
			log.Fatalf("error initializing db: %v", err)
		}
	case "help":
		flag.Usage()
	default:
		log.Fatalf("invalid command \"%s\"", command)
	}
}
