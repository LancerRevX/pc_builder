package database

import (
	"database/sql"
	"fmt"
)

type Brand struct {
	Id int64
	Name string
}

type BrandFilter = func()

func GetBrands(filters ...BrandFilter) ([]Brand, error) {
	rows, err := Db.Query("SELECT name FROM brands")
	if err != nil {
		return nil, fmt.Errorf("error selecting: %s", err)
	}

	result := []Brand{}
	for rows.Next() {
		brand := Brand{}
		err = rows.Scan(&brand.Name)
		if err != nil {
			return nil, fmt.Errorf("error scanning name: %s", err)
		}
		result = append(result, brand)
	}

	return result, nil
}

func GetBrandByName(name string) (*Brand, error) {
	if Db == nil {
		return nil, fmt.Errorf("database is not connected")
	}

	row := Db.QueryRow("SELECT id FROM brand WHERE name LIKE $1", name)
	if row.Err() != nil {
		return nil, fmt.Errorf("error selecting brand: %s", row.Err())
	}


	brand := Brand{Name: name}
	err := row.Scan(&brand.Id)
	switch err {
	case sql.ErrNoRows:
		return nil, nil
	case nil:
		break
	default:
		return nil, fmt.Errorf("error scanning brand: %s", err)
	}

	return &brand, nil
}