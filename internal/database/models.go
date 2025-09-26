package database

import "gorm.io/gorm"

type Brand struct {
	gorm.Model
	Name string `gorm:"unique"`
}

type Shop struct {
	gorm.Model
	Name string `gorm:"unique"`
}

type Part struct {
	gorm.Model
	BrandID uint
	Brand   Brand
	ShopID  uint
	Shop    Shop
	Name    string
	Url     string
	Price   int
}

type CPU struct {
	gorm.Model
	PartID uint
	Part
}