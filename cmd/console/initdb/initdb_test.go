package initdb

import (
	"fmt"
	"pcbuild/internal/database"
	"testing"
)

func TestCommandLine(t *testing.T) {
	args := []string{}
	db, err := database.Connect()
	if err != nil {
		t.Fatal(err)
	}

	for i := range 3 {
		t.Run(fmt.Sprintf("Run #%d", i), func(t *testing.T) {
			err := CommandLine(args)
			if err != nil {
				t.Fatal(err)
			}

			var brandsCount int64
			result := db.Model(&database.Brand{}).Count(&brandsCount)
			if result.Error != nil {
				t.Fatal(err)
			}
			const brandsCountWant = 4
			if brandsCount != brandsCountWant {
				t.Errorf("brands count = %d; want %d", brandsCount, brandsCountWant)
			}

			var shopsCount int64
			result = db.Model(&database.Shop{}).Count(&shopsCount)
			if result.Error != nil {
				t.Fatal(err)
			}
			const shopsCountWant = 3
			if shopsCount != shopsCountWant {
				t.Errorf("shops count = %d; want %d", shopsCount, shopsCountWant)
			}
		})

	}

}
