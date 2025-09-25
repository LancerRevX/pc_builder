package database

import "fmt"

func AddCpu(shopId, brandId int64, name, url string, price int) (int64, error) {
	if Db == nil {
		return 0, fmt.Errorf("database is not connected")
	}

	return 0, nil
}
