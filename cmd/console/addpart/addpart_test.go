package addpart

import (
	"fmt"
	"pcbuild/cmd/console/initdb"
	"pcbuild/internal/database"
	"testing"

	"gorm.io/gorm"
)

func TestAddPart(t *testing.T) {
	initdb.CommandLine([]string{})

	db, err := database.Connect()
	if err != nil {
		t.Fatal(err)
	}

	parts := []struct {
		url          string
		brand        string
		shop         string
		nameContains string
	}{
		{
			url:          "https://www.dns-shop.ru/product/2e034082fd08ed20/processor-amd-ryzen-threadripper-pro-5995wx-oem/",
			brand:        "AMD",
			shop:         "DNS",
			nameContains: "Ryzen Threadripper",
		},
	}

	for i, partData := range parts {
		testName := fmt.Sprintf("Part #%d: %s %s from %s", i, partData.brand, partData.nameContains, partData.shop)
		t.Run(testName, func(t *testing.T) {
			var part *database.Part
			result := db.Joins("Brand", db.Where(&database.Brand{Name: partData.brand})).First(&part)
			if result.Error != gorm.ErrRecordNotFound {
				t.Fatal(result.Error)
			}
		})
	}
}
