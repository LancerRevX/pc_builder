package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
)

func loadBrands(db *sql.DB) error {
	_, err := db.Exec("DELETE FROM brands")
	if err != nil {
		return fmt.Errorf("error deleting brands: %s", err)
	}

	file, err := os.Open("json/brands.json")
	if err != nil {
		return fmt.Errorf("error opening brands file: %s", err)
	}

	brandNames := []string{}
	err = json.NewDecoder(file).Decode(&brandNames)
	if err != nil {
		return fmt.Errorf("json error: %s", err)
	}

	query := "INSERT INTO brands(name) VALUES "
	queryArgs := make([]any, len(brandNames))
	for i, brandName := range brandNames {
		if i > 0 {
			query += ", "
		}
		query += fmt.Sprintf("($%d)", i+1)
		queryArgs[i] = brandName
	}
	_, err = db.Exec(query, queryArgs...)
	if err != nil {
		return fmt.Errorf("error inserting: %s", err)
	}

	return nil
}
