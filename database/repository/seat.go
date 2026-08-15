package database

import(
	"github.com/WDaily/ticketing/models"
	"gorm.io/gorm"
)

type seatDb struct{
	db *gorm.DB
}

func NewSeatDb(db* gorm.DB) models.SeatDatabase{
	return &seatDb{db}
}

func (db*seatDb) AddSeat(seat *[]models.Seat) error{
	err := db.db.Create(seat).Error
	
	if err != nil{
		return err
	}
	return nil
}

func (db * seatDb) GetSeats(eventId uint)([]models.Seat, error) {
	var seats []models.Seat

	if err := db.db.Where("eventID = ?",eventId).Find(&seats).Error; err != nil{
		return []models.Seat{}, err
	}
	return seats, nil
}

func (db * seatDb) GetSeat(seatId uint)(models.Seat, error) {
	var seat models.Seat

	if err := db.db.Where("id = ?",seatId).Find(&seat).Error; err != nil{
		return models.Seat{}, err
	}
	return seat, nil
}

func (db * seatDb) UpdateSeat(seat * models.Seat) error{

	if err := db.db.Save(seat).Error; err != nil {
		return err
	}
	return nil
}