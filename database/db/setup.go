package database 

import(
	"gorm.io/gorm"
	"github.com/glebarez/sqlite"

	"github.com/WDaily/ticketing/models"
)


func Open(url string) (*gorm.DB,error) {

	db, err := gorm.Open(sqlite.Open(url), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db,nil
}

func AutoMigrate(db *gorm.DB){
	db.AutoMigrate(&models.Event{},&models.Seat{},&models.Payment{}, &models.Section{}, &models.User{})
}