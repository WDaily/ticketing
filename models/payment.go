package models

import(
	"time"
)

type PaymentDatabase interface{
	AddPayment(payment*Payment) error
}

type PaymentService interface{
	Process(amount uint, number uint) (string, error)
}

type Payment struct{
	ID  			uint 		`gorm:"primaryKey" json:"Id"`
	PaymentRef 		string 		`gorm:"column:paymentRef" json:"-"` 
	Amount		 	uint 		`json:"amount"`
	Tickets 		uint 		`json:"tickets"`
	Number 			uint  		`json:"number"`
	CreatedAt		time.Time 	`gorm:"column:createdAt" json:"-"`
	UpdatedAt		time.Time 	`gorm:"column:updatedAt" json:"-"`
	Seat           []Seat 		`gorm:"foreignKey:PaymentID" json:"-"`
}
