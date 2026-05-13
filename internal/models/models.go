package models

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Kontejner koji sadrži GORM konekciju te dvije modelne strukture. Prosljeđuje se kroz aplikaciju kao jedinstveni izvor za bazu podataka.
type DBModel struct {
	Order OrderModel
	User  UserModel
	DB    *gorm.DB
}

// Otvara konekciju, a zatim poziva AutoMigrate koji stvara ili ažurira tabele i vraća potpuno povezani DBModel.
func InitDB(dataSourceName string) (*DBModel, error) {
	db, err := gorm.Open(sqlite.Open(dataSourceName), &gorm.Config{})

	if err != nil {
		return nil, fmt.Errorf("Failed to open database: %v", err)
	}

	err = db.AutoMigrate(&Order{}, &OrderItem{}, &User{})
	if err != nil {
		return nil, fmt.Errorf("Failed to migrate database %v", err)
	}

	dbModel := &DBModel{
		DB:    db,
		Order: OrderModel{DB: db},
		User:  UserModel{DB: db},
	}

	return dbModel, nil
}
