package models

import(
	"time"
)

type SeatDatabase interface{
	AddSeat(seat*[]Seat) error
	GetSeats(eventId uint) ([]Seat, error)
	GetSeat(seatId uint) (Seat, error)
	UpdateSeat(seat*Seat) error
}

type Seat struct{
	ID  			uint 		`gorm:"primaryKey" json:"Id"`
	Name 			string 		`gorm:"column:passangerNames" json:"names"`
	Email			string		`json:"email"`
	Booked     		string 		`json:"booked"`
	BookedAt 		string	 	`gorm:"column:bookedAt" json:"bookedAt"`
	Tickets 		uint 		`json:"tickets"`
	CreatedAt		time.Time 	`gorm:"column:createdAt" json:"createdAt"`
	UpdatedAt		time.Time 	`gorm:"column:updatedAt" json:"-"`
	SectionID 		uint 		`gorm:"column:sectionID" 	json:"sectionID"`
	PaymentID 		uint 		`gorm:"column:paymentID" json:"paymentID"`
}