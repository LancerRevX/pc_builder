package initdb

import (
	"encoding/json"
	"fmt"
	"log"
	"pcbuild/internal/database"

	"gorm.io/gorm"
)

func loadShops(db *gorm.DB) error {
	shopNames := []string{}
	err := json.Unmarshal(shopsJson, &shopNames)
	if err != nil {
		return fmt.Errorf("json error: %v", err)
	}

	shops := make([]database.Shop, len(shopNames))
	for i, shopName := range shopNames {
		shops[i].Name = shopName
		log.Printf(`Shop #%d: "%s"`, i+1, shopName)
	}

	result := db.Create(&shops)
	if result.Error != nil {
		return fmt.Errorf("error creating: %v", result.Error)
	}

	return nil
}
