package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
)

func loadShops(db *sql.DB) error {
	_, err := db.Exec("DELETE FROM shops")
	if err != nil {
		return fmt.Errorf("error deleting: %s", err)
	}

	file, err := os.Open("json/shops.json")
	if err != nil {
		return fmt.Errorf("error opening file: %s", err)
	}

	shopNames := []string{}
	err = json.NewDecoder(file).Decode(&shopNames)
	if err != nil {
		return fmt.Errorf("json error: %s", err)
	}

	query := "INSERT INTO shops(name) VALUES "
	queryArgs := make([]any, len(shopNames))
	for i, shopName := range shopNames {
		if i > 0 {
			query += ", "
		}
		query += fmt.Sprintf("($%d)", i+1)
		queryArgs[i] = shopName
	}
	_, err = db.Exec(query, queryArgs...)
	if err != nil {
		return fmt.Errorf("error inserting: %s", err)
	}

	return nil
}
