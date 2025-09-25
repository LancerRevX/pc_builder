package database

import (
	"database/sql"
	"fmt"
)

type Shop struct {
	Id int64
	Name string
}

func GetShopByName(name string) (*Shop, error) {
	if Db == nil {
		return nil, fmt.Errorf("database is not connected")
	}

	row := Db.QueryRow("SELECT id FROM shop WHERE name LIKE $1", name)
	if row.Err() != nil {
		return nil, fmt.Errorf("error selecting: %s", row.Err())
	}


	shop := Shop{Name: name}
	err := row.Scan(&shop.Id)
	switch err {
	case sql.ErrNoRows:
		return nil, nil
	case nil:
		break
	default:
		return nil, fmt.Errorf("error scanning: %s", err)
	}

	return &shop, nil
}