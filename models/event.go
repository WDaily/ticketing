package models

import(
	"time"
)

type EventDatabase interface{
	AddEvent(event* Event) error
	GetEvents(route string, date string) ([]Event, error)
	CustomEvent(eventId uint) (Event, error)
	Events() ([]Event, error)

	UserEvents(userId uint) ([]Event,error)
	UserTickets(eventId uint) ([]Section, error)
	CreateSection(t Section) error
}

type Event struct{
	ID  		uint 		`gorm:"primaryKey" json:"ID"`
	Image		string		`json:"image"`
	Name 		string 		`json:"name"`
	Description	string		`json:"description"`
	Organiser 	string 		`json:"organiser"`
	Date  		string	 	`json:"date"`
	Time 		string	 	`json:"time"`
	Venue		string		`json:"venue"`
	Capacity	uint 		`gorm:"default:45" json:"capacity"`
	CreatedAt	time.Time 	`gorm:"column:createdAt" json:"-"`
	UpdatedAt	time.Time 	`gorm:"column:updatedAt" json:"-"`
	UserID 		uint 		`gorm:"column:userID" json:"-"`
	Section 	[]Section 	`gorm:"foreignKey:EventID" json:"section"`
}

type CustomEvent struct{
	ID 			uint 		`json:"eventId"`
	Name 		string		`json:"name"`
	Organiser 	string 		`json:"organiser"`
	venue		string		`json:"venue"`
	Date 		string	 	`json:"date"`
	Time 		string 		`json:"time"`
	Section 	[]Section 	`json:"section"`
}

type Section struct{
	ID  		uint 		`gorm:"primaryKey" json:"ID"`
	Name		string		`json:"name"`
	Capacity	uint  		`json:"capacity"`
	Amount		uint		`json:"amount"`
	CreatedAt	time.Time 	`gorm:"column:createdAt" json:"-"`
	UpdatedAt	time.Time 	`gorm:"column:updatedAt" json:"-"`
	EventID 	uint 		`gorm:"column:eventID"	json:"-"`
	Seat 		[]Seat 		`gorm:"foreignKey:SectionID" json:"seats"`

}

type Tickets struct{
	Name	  			string		`json:"name"`
	Capacity			uint 		`json:"capacity"` 
	Amount				uint  		`json:"amount"` 
	Seat 				[]Seat		`json:"seats"`
}