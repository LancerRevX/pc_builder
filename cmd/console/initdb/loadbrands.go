package initdb

import (
	"encoding/json"
	"fmt"
	"log"
	"pcbuild/internal/database"

	"gorm.io/gorm"
)

func loadBrands(db *gorm.DB) error {
	brandNames := []string{}
	err := json.Unmarshal(brandsJson, &brandNames)
	if err != nil {
		return fmt.Errorf("json error: %s", err)
	}

	brands := make([]database.Brand, len(brandNames))
	for i, brandName := range brandNames {
		brands[i].Name = brandName
		log.Printf(`Brand #%d: "%s"`, i+1, brandName)
	}

	result := db.Create(&brands)
	if result.Error != nil {
		return fmt.Errorf("error creating: %v", result.Error)
	}

	return nil
}
