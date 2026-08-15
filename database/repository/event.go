package database

import(
	"log"
	"time"
	"gorm.io/gorm"
	"github.com/WDaily/ticketing/models"
)

type eventDb struct{
	db *gorm.DB
}

func NewEventDb (db * gorm.DB) models.EventDatabase{
	return &eventDb{db}
}

func (db*eventDb) AddEvent(event *models.Event) error{
	err := db.db.Create(event).Error
	if err != nil{
		return err
	}
	return nil
}

func (db*eventDb) GetEvents(name string, date string) ([]models.Event,error){
	var event []models.Event

	err := db.db.Where("name = ? AND date = ?",name, date).Find(&event).Error

	if err != nil{
		return []models.Event{}, err
	}
	return event, nil
}

func (db*eventDb) CustomEvent(eventId uint) (models.Event, error){
	var event models.Event

	if err := db.db.Preload("Section").Find(&event, eventId).Error; err != nil{
		return models.Event{}, err
	}
	return event, nil
}

func (db*eventDb) Events() ([]models.Event, error){
	var events []models.Event

	if err := db.db.Raw("SELECT * FROM events").Scan(&events).Error; err != nil{
		return []models.Event{}, err
	}

	return events, nil
}

func (db*eventDb) UserEvents(userId uint) ([]models.Event,error){
	var event []models.Event

	err := db.db.Where("userID = ?", userId).Find(&event).Error
	if err != nil{
		return []models.Event{}, err
	}
	return event, nil
}

func (db*eventDb) UserTickets(eventId uint) ([]models.Section, error){
	var t []models.Section
	if err := db.db.Preload("Seat").Find(&t, "eventID = ?", eventId).Error; err != nil{
		return []models.Section{}, err
	}

	return t, nil
}

func (db*eventDb) CreateSection(t models.Section) error{
	err := db.db.Create(&t).Error
	if err != nil{
		return err
	}
	return nil
}

func LoadEvent(db *gorm.DB){

	t := time.Now().UTC()
	currentTime:= t.Format("15:04:05")

	events := []models.Event{{Name:"event A1",Organiser:"organiser a1",Date:"14-03-2026",Time:currentTime},{Name:"event A2",Organiser:"organiser a2",Date:"17-03-2026",Time:currentTime},{Name:"event A3",Organiser:"organiser a3",Date:"20-03-2026",Time:currentTime},{Name:"event A4",Organiser:"organiser a4",Date:"17-03-2026",Time:currentTime},{Name:"event A5",Organiser:"organiser a5",Date:"20-03-2026",Time:currentTime}}

	if err := db.Create(&events); err != nil{
		log.Printf("error occurred during create:%s\n",err)
	}
}